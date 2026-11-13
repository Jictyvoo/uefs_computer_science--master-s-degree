package reviewer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/synctest"
)

var (
	errWriteFailed  = errors.New("write failed")
	errReadFailed   = errors.New("read failed")
	errStillBlocked = errors.New("review still blocked after cancel")
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errWriteFailed }

type chunkReader struct {
	chunks []string
	cancel context.CancelFunc
}

func (source *chunkReader) Read(buffer []byte) (int, error) {
	if len(source.chunks) == 0 {
		return 0, io.EOF
	}
	chunk := source.chunks[0]
	source.chunks = source.chunks[1:]
	if len(source.chunks) == 0 {
		source.cancel()
	}
	return copy(buffer, chunk), nil
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errReadFailed }

type cancelingReader struct {
	reader io.Reader
	cancel context.CancelFunc
}

func (source cancelingReader) Read(buffer []byte) (int, error) {
	count, err := source.reader.Read(buffer)
	source.cancel()
	return count, err
}

func mixedForm() Form {
	return Form{
		Text: "Article X",
		Questions: []Question{
			{Key: "relevant", Label: "Relevant?", Kind: KindYesNo},
			{
				Key: "area", Label: "Area", Kind: KindChoice,
				Choices: []Choice{
					{Value: "ka1", Label: "Requirements"},
					{Value: "ka2", Label: "Design"},
				},
			},
			{Key: "note", Label: "Note", Kind: KindText, Optional: true},
		},
	}
}

func gatedForm() Form {
	return Form{Questions: []Question{
		{Key: "done", Label: "Done?", Kind: KindYesNo},
		{Key: "reason", Label: "Reason", Kind: KindText, OnlyIf: "done"},
	}}
}

type reviewCase struct {
	name              string
	form              Form
	input             string
	isCancelledBefore bool
	cancelsOnRead     bool
	chunks            []string
	failsWrite        bool
	failsRead         bool
	want              string
	wantShown         []string
	wantErr           error
}

func (testCase reviewCase) check(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if testCase.isCancelledBefore {
		cancel()
	}
	var input io.Reader = strings.NewReader(testCase.input)
	if testCase.cancelsOnRead {
		input = cancelingReader{reader: input, cancel: cancel}
	}
	if testCase.chunks != nil {
		input = &chunkReader{chunks: testCase.chunks, cancel: cancel}
	}
	if testCase.failsRead {
		input = failingReader{}
	}
	var shown bytes.Buffer
	var output io.Writer = &shown
	if testCase.failsWrite {
		output = failingWriter{}
	}
	got, err := NewTerminal(input, output).Review(ctx, testCase.form)
	if !errors.Is(err, testCase.wantErr) {
		t.Fatalf("err = %v, want %v", err, testCase.wantErr)
	}
	if string(got) != testCase.want {
		t.Fatalf("got = %s, want %s", got, testCase.want)
	}
	for _, fragment := range testCase.wantShown {
		if !strings.Contains(shown.String(), fragment) {
			t.Fatalf("output %q lacks %q", shown.String(), fragment)
		}
	}
}

func runReviewCases(t *testing.T, testCases []reviewCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			testCase.check(t)
		})
	}
}

func TestTerminalReview(t *testing.T) {
	t.Parallel()

	testCases := []reviewCase{
		{
			name:  "every kind answered",
			form:  mixedForm(),
			input: "s\n2\nlooks fine\n",
			want:  `{"relevant":true,"area":"ka2","note":"looks fine"}`,
			wantShown: []string{
				"Article X", "Relevant?", "1) Requirements", "2) Design", "Note (Enter to skip)",
			},
		},
		{
			name:  "last line without a newline",
			form:  mixedForm(),
			input: "s\n2\nend",
			want:  `{"relevant":true,"area":"ka2","note":"end"}`,
		},
		{
			name:  "windows line endings",
			form:  mixedForm(),
			input: "s\r\n1\r\nok\r\n",
			want:  `{"relevant":true,"area":"ka1","note":"ok"}`,
		},
		{
			name:  "conditional question skipped",
			form:  gatedForm(),
			input: "n\n",
			want:  `{"done":false,"reason":null}`,
		},
		{
			name:  "conditional question asked",
			form:  gatedForm(),
			input: "s\nbecause\n",
			want:  `{"done":true,"reason":"because"}`,
		},
		{
			name:  "form without questions",
			form:  Form{Text: "just read"},
			input: "",
			want:  `{}`,
		},
		{
			name:    "input ends before the first answer",
			form:    mixedForm(),
			input:   "",
			wantErr: ErrAborted,
		},
		{
			name:    "input ends in the middle of the form",
			form:    mixedForm(),
			input:   "s\n",
			wantErr: ErrAborted,
		},
		{
			name:    "input ends while an answer is invalid",
			form:    mixedForm(),
			input:   "s\nnope\n",
			wantErr: ErrAborted,
		},
		{
			name:    "invalid form is rejected before asking",
			form:    Form{Questions: []Question{{Key: "pick", Kind: KindChoice}}},
			input:   "1\n",
			wantErr: ErrInvalidForm,
		},
		{
			name:              "cancelled before the first question",
			form:              mixedForm(),
			input:             "s\n1\nx\n",
			isCancelledBefore: true,
			wantErr:           context.Canceled,
		},
		{
			name:          "cancelled between questions",
			form:          mixedForm(),
			input:         "s\n1\nx\n",
			cancelsOnRead: true,
			wantErr:       context.Canceled,
		},
		{
			name:    "cancelled while the last answer arrives",
			form:    mixedForm(),
			chunks:  []string{"s\n2\n", "x\n"},
			wantErr: context.Canceled,
		},
		{
			name:      "input cannot be read",
			form:      mixedForm(),
			failsRead: true,
			wantErr:   errReadFailed,
		},
		{
			name:       "output cannot be written",
			form:       mixedForm(),
			input:      "s\n1\nx\n",
			failsWrite: true,
			wantErr:    errWriteFailed,
		},
	}
	runReviewCases(t, testCases)
}

func TestTerminalReviewSequence(t *testing.T) {
	t.Parallel()

	gate := Form{Questions: []Question{{Key: "gate", Label: "Gate?", Kind: KindYesNo}}}
	long := strings.Repeat("x", 5000)
	testCases := []struct {
		name  string
		forms []Form
		input string
		want  []string
	}{
		{
			name:  "three short forms on one pipe",
			forms: []Form{gate, gate, gate},
			input: "s\nn\ns\n",
			want:  []string{`{"gate":true}`, `{"gate":false}`, `{"gate":true}`},
		},
		{
			name:  "answers past four kilobytes",
			forms: []Form{mixedForm(), mixedForm(), mixedForm(), gate},
			input: "s\n1\n" + long + "\nn\n2\n\ns\n1\nlast\nn\n",
			want: []string{
				`{"relevant":true,"area":"ka1","note":"` + long + `"}`,
				`{"relevant":false,"area":"ka2","note":null}`,
				`{"relevant":true,"area":"ka1","note":"last"}`,
				`{"gate":false}`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}
			t.Cleanup(func() { _ = reader.Close() })
			if _, err = writer.WriteString(testCase.input); err != nil {
				t.Fatalf("write input: %v", err)
			}
			if err = writer.Close(); err != nil {
				t.Fatalf("close writer: %v", err)
			}
			terminal := NewTerminal(reader, io.Discard)
			for idx, form := range testCase.forms {
				got, reviewErr := terminal.Review(context.Background(), form)
				if reviewErr != nil {
					t.Fatalf("form %d: Review() = %v", idx, reviewErr)
				}
				if string(got) != testCase.want[idx] {
					t.Fatalf("form %d: got = %.120s, want %.120s", idx, got, testCase.want[idx])
				}
			}
		})
	}
}

func TestTerminalReviewMissingStreams(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		terminal *Terminal
	}{
		{name: "no input", terminal: NewTerminal(nil, io.Discard)},
		{name: "no output", terminal: NewTerminal(strings.NewReader("s\n1\nx\n"), nil)},
		{name: "zero value", terminal: &Terminal{}},
		{name: "nil terminal"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := testCase.terminal.Review(context.Background(), mixedForm())
			if !errors.Is(err, ErrNoTerminal) {
				t.Fatalf("err = %v, want %v", err, ErrNoTerminal)
			}
			if got != nil {
				t.Fatalf("got = %s, want nothing", got)
			}
		})
	}
}

func TestTerminalReviewCancelsBlockedRead(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
	}{
		{name: "blocked on the first question"},
		{name: "blocked on a later question", input: "s\n"},
		{name: "blocked on the last question", input: "s\n2\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				reader, writer := io.Pipe()
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				terminal := NewTerminal(reader, io.Discard)
				done := make(chan error, 1)
				go func() {
					_, err := terminal.Review(ctx, mixedForm())
					done <- err
				}()
				if testCase.input != "" {
					go func() { _, _ = io.WriteString(writer, testCase.input) }()
				}
				synctest.Wait()
				cancel()
				synctest.Wait()
				err := errStillBlocked
				select {
				case err = <-done:
				default:
				}
				_ = writer.Close()
				synctest.Wait()
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("err = %v, want %v", err, context.Canceled)
				}
			})
		})
	}
}

func TestTerminalReadLineDropsLineRacingCancel(t *testing.T) {
	t.Parallel()

	const rounds = 200
	testCases := []struct {
		name           string
		isLineReady    bool
		wantNextLine   string
		wantIsReadHeld bool
	}{
		{name: "line already read when cancelled", isLineReady: true, wantNextLine: "fresh"},
		{name: "read still blocked when cancelled", wantNextLine: "stale", wantIsReadHeld: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			for round := range rounds {
				terminal := NewTerminal(strings.NewReader("fresh\n"), io.Discard)
				terminal.pending = make(chan lineResult, 1)
				if testCase.isLineReady {
					terminal.pending <- lineResult{line: "stale\n"}
				}
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				run := &session{terminal: terminal}
				if _, err := run.readLine(ctx); !errors.Is(err, context.Canceled) {
					t.Fatalf("round %d: err = %v, want %v", round, err, context.Canceled)
				}
				if isHeld := terminal.pending != nil; isHeld != testCase.wantIsReadHeld {
					t.Fatalf("round %d: pending kept = %v, want %v", round, isHeld, testCase.wantIsReadHeld)
				}
				if !testCase.isLineReady {
					terminal.pending <- lineResult{line: "stale\n"}
				}
				got, err := run.readLine(context.Background())
				if err != nil {
					t.Fatalf("round %d: next readLine() err = %v", round, err)
				}
				if got != testCase.wantNextLine {
					t.Fatalf("round %d: next line = %q, want %q", round, got, testCase.wantNextLine)
				}
			}
		})
	}
}

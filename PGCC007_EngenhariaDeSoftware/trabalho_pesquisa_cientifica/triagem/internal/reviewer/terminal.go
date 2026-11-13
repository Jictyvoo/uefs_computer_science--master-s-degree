package reviewer

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	ErrAborted    = errors.New("review aborted before completion")
	ErrNoTerminal = errors.New("terminal input or output missing")
)

type lineResult struct {
	line string
	err  error
}

type Terminal struct {
	reader  *bufio.Reader
	out     io.Writer
	pending chan lineResult
}

type session struct {
	terminal *Terminal
	err      error
}

func NewTerminal(in io.Reader, out io.Writer) *Terminal {
	terminal := &Terminal{out: out}
	if in != nil {
		terminal.reader = bufio.NewReader(in)
	}
	return terminal
}

func (terminal *Terminal) Review(ctx context.Context, form Form) ([]byte, error) {
	if terminal == nil || terminal.reader == nil || terminal.out == nil {
		return nil, ErrNoTerminal
	}
	if err := form.validate(); err != nil {
		return nil, err
	}
	run := &session{terminal: terminal}
	run.say(form.Text + "\n\n")
	isYes := make(map[string]bool, len(form.Questions))
	var encoded bytes.Buffer
	encoded.WriteByte('{')
	for idx, question := range form.Questions {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("review stopped: %w", err)
		}
		var value any
		if question.OnlyIf == "" || isYes[question.OnlyIf] {
			var err error
			if value, err = run.ask(ctx, question); err != nil {
				return nil, err
			}
		}
		if answer, isBool := value.(bool); isBool {
			isYes[question.Key] = answer
		}
		appendField(&encoded, idx, question.Key, value)
	}
	encoded.WriteByte('}')
	return encoded.Bytes(), nil
}

func appendField(encoded *bytes.Buffer, idx int, key string, value any) {
	if idx > 0 {
		encoded.WriteByte(',')
	}
	encoded.Write(encode(key))
	encoded.WriteByte(':')
	encoded.Write(encode(value))
}

func encode(value any) []byte {
	content, _ := json.Marshal(value)
	return content
}

func (run *session) say(text string) {
	if run.err == nil {
		_, run.err = io.WriteString(run.terminal.out, text)
	}
}

func (run *session) readLine(ctx context.Context) (string, error) {
	if run.err != nil {
		return "", fmt.Errorf("write question: %w", run.err)
	}
	terminal := run.terminal
	if terminal.pending == nil {
		pending := make(chan lineResult, 1)
		terminal.pending = pending
		go func() {
			line, err := terminal.reader.ReadString('\n')
			pending <- lineResult{line: line, err: err}
		}()
	}
	var result lineResult
	select {
	case <-ctx.Done():
		select {
		case <-terminal.pending:
			terminal.pending = nil
		default:
		}
		return "", fmt.Errorf("review stopped: %w", ctx.Err())
	case result = <-terminal.pending:
		terminal.pending = nil
	}
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("review stopped: %w", err)
	}
	isEnd := errors.Is(result.err, io.EOF)
	if isEnd && result.line == "" {
		return "", fmt.Errorf("read answer: %w", ErrAborted)
	}
	if result.err != nil && !isEnd {
		return "", fmt.Errorf("read answer: %w", result.err)
	}
	return strings.TrimSpace(result.line), nil
}

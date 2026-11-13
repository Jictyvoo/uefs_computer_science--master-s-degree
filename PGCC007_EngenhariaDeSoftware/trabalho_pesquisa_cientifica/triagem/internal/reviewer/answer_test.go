package reviewer

import (
	"encoding/json"
	"errors"
	"testing"
)

func hasKey(key string) func(json.RawMessage) bool {
	return func(raw json.RawMessage) bool {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return false
		}
		_, isPresent := fields[key]
		return isPresent
	}
}

func TestLastObject(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		output     string
		isComplete func(json.RawMessage) bool
		want       string
		wantErr    error
	}{
		{
			name:       "single object",
			output:     `{"a":"1"}`,
			isComplete: hasKey("a"),
			want:       `{"a":"1"}`,
		},
		{
			name:       "object surrounded by free text",
			output:     "notes\n{\"a\":\"1\"}\nthat is all\n",
			isComplete: hasKey("a"),
			want:       `{"a":"1"}`,
		},
		{
			name:       "last complete object wins",
			output:     "{\"a\":\"first\"}\nnoise\n{\"a\":\"second\"}\n",
			isComplete: hasKey("a"),
			want:       `{"a":"second"}`,
		},
		{
			name:       "later incomplete object is skipped",
			output:     "{\"a\":\"kept\"}\n{\"x\":1}\n",
			isComplete: hasKey("a"),
			want:       `{"a":"kept"}`,
		},
		{
			name:       "earlier incomplete object is skipped",
			output:     "{\"x\":1}\n{\"a\":\"kept\"}\n",
			isComplete: hasKey("a"),
			want:       `{"a":"kept"}`,
		},
		{
			name:       "stray brace before the object",
			output:     "a { is not json\n{\"a\":\"1\"}",
			isComplete: hasKey("a"),
			want:       `{"a":"1"}`,
		},
		{
			name:       "nested object does not hide the outer one",
			output:     `{"a":{"b":"c"}}`,
			isComplete: hasKey("a"),
			want:       `{"a":{"b":"c"}}`,
		},
		{
			name:   "nested object is not a candidate",
			output: `{"a":{"b":1}}`,
			want:   `{"a":{"b":1}}`,
		},
		{
			name:   "braces inside a string are not candidates",
			output: `{"note":"use {} here"}`,
			want:   `{"note":"use {} here"}`,
		},
		{
			name:       "nested object does not satisfy the predicate",
			output:     `{"x":{"a":1}}`,
			isComplete: hasKey("a"),
			wantErr:    ErrNoAnswer,
		},
		{
			name:   "nil predicate accepts the last object",
			output: `{"a":1} {"b":2}`,
			want:   `{"b":2}`,
		},
		{
			name:       "empty output",
			output:     "",
			isComplete: hasKey("a"),
			wantErr:    ErrNoAnswer,
		},
		{
			name:       "no json at all",
			output:     "notes",
			isComplete: hasKey("a"),
			wantErr:    ErrNoAnswer,
		},
		{
			name:       "truncated object",
			output:     `{"a":"1"`,
			isComplete: hasKey("a"),
			wantErr:    ErrNoAnswer,
		},
		{
			name:       "only incomplete objects",
			output:     `{"x":1} {"y":2}`,
			isComplete: hasKey("a"),
			wantErr:    ErrNoAnswer,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := LastObject(testCase.output, testCase.isComplete)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if string(got) != testCase.want {
				t.Fatalf("got = %s, want %s", got, testCase.want)
			}
		})
	}
}

package reviewer

import (
	"encoding/json"
	"errors"
	"strings"
)

var ErrNoAnswer = errors.New("no json answer in reviewer output")

func LastObject(
	output string, isComplete func(json.RawMessage) bool,
) (json.RawMessage, error) {
	var found json.RawMessage
	for offset := 0; offset < len(output); {
		next := strings.IndexByte(output[offset:], '{')
		if next < 0 {
			break
		}
		offset += next
		var candidate json.RawMessage
		decodeErr := json.NewDecoder(strings.NewReader(output[offset:])).Decode(&candidate)
		if decodeErr != nil {
			offset++
			continue
		}
		offset += len(candidate)
		if isComplete == nil || isComplete(candidate) {
			found = candidate
		}
	}
	if found == nil {
		return nil, ErrNoAnswer
	}
	return found, nil
}

package busca

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var ErrBibTeX = errors.New("malformed bibtex")

type Entry struct {
	Type   string
	Key    string
	Fields map[string]string
}

type parser struct {
	text     string
	position int
}

func ParseBibTeX(reader io.Reader) ([]Entry, error) {
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read bibtex: %w", err)
	}
	source := parser{text: string(content)}
	var entries []Entry
	for {
		start := strings.IndexByte(source.text[source.position:], '@')
		if start < 0 {
			return entries, nil
		}
		source.position += start + 1
		entry, isEntry, entryErr := source.entry()
		if entryErr != nil {
			return nil, entryErr
		}
		if isEntry {
			entries = append(entries, entry)
		}
	}
}

func (source *parser) entry() (entry Entry, isEntry bool, err error) {
	kind := textkey.Fold(source.until("{"))
	if source.position >= len(source.text) {
		return Entry{}, false, fmt.Errorf("%w: entry without body", ErrBibTeX)
	}
	source.position++
	if kind == "comment" || kind == "string" || kind == "preamble" {
		_, err = source.braced()
		return Entry{}, false, err
	}
	key := strings.TrimSpace(source.until(","))
	if source.position >= len(source.text) {
		return Entry{}, false, fmt.Errorf("%w: entry without key", ErrBibTeX)
	}
	source.position++
	values, fieldsErr := source.readFields()
	if fieldsErr != nil {
		return Entry{}, false, fieldsErr
	}
	return Entry{Type: strings.TrimSpace(kind), Key: key, Fields: values}, true, nil
}

func (source *parser) readFields() (map[string]string, error) {
	fields := map[string]string{}
	for {
		source.skip(" \t\r\n,")
		if source.position >= len(source.text) {
			return nil, fmt.Errorf("%w: unterminated entry", ErrBibTeX)
		}
		if source.text[source.position] == '}' {
			source.position++
			return fields, nil
		}
		name := textkey.Fold(source.until("="))
		if source.position >= len(source.text) || name == "" {
			return nil, fmt.Errorf("%w: field without value", ErrBibTeX)
		}
		source.position++
		source.skip(" \t\r\n")
		value, err := source.value()
		if err != nil {
			return nil, err
		}
		fields[name] = value
	}
}

func (source *parser) value() (string, error) {
	if source.position >= len(source.text) {
		return "", fmt.Errorf("%w: missing value", ErrBibTeX)
	}
	switch source.text[source.position] {
	case '{':
		source.position++
		return source.braced()
	case '"':
		source.position++
		return source.quoted()
	}
	return strings.TrimSpace(source.until(",}")), nil
}

func (source *parser) braced() (string, error) {
	depth := 1
	begin := source.position
	for ; source.position < len(source.text); source.position++ {
		switch source.text[source.position] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				value := source.text[begin:source.position]
				source.position++
				return strings.TrimSpace(value), nil
			}
		}
	}
	return "", fmt.Errorf("%w: unbalanced braces", ErrBibTeX)
}

func (source *parser) quoted() (string, error) {
	begin := source.position
	for ; source.position < len(source.text); source.position++ {
		if source.text[source.position] == '"' && source.text[source.position-1] != '\\' {
			value := source.text[begin:source.position]
			source.position++
			return strings.TrimSpace(value), nil
		}
	}
	return "", fmt.Errorf("%w: unterminated quote", ErrBibTeX)
}

func (source *parser) until(stops string) string {
	begin := source.position
	for source.position < len(source.text) && !strings.ContainsRune(stops, rune(source.text[source.position])) {
		source.position++
	}
	return source.text[begin:source.position]
}

func (source *parser) skip(characters string) {
	for source.position < len(source.text) && strings.ContainsRune(characters, rune(source.text[source.position])) {
		source.position++
	}
}

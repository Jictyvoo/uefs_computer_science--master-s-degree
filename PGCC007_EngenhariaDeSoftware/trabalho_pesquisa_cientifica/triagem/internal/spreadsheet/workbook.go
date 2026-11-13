package spreadsheet

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrMissingPart = errors.New("xlsx part not found")

type Workbook struct {
	archive *zip.ReadCloser
	strings []string
}

type richText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (text richText) String() string {
	if len(text.Runs) == 0 {
		return text.Text
	}
	var builder strings.Builder
	for _, run := range text.Runs {
		builder.WriteString(run.Text)
	}
	return builder.String()
}

func Open(path string) (*Workbook, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("open xlsx: %w", err)
	}
	workbook := &Workbook{archive: archive}
	if workbook.strings, err = workbook.readSharedStrings(); err != nil {
		return nil, errors.Join(err, archive.Close())
	}
	return workbook, nil
}

func (workbook *Workbook) Close() error {
	if err := workbook.archive.Close(); err != nil {
		return fmt.Errorf("close xlsx: %w", err)
	}
	return nil
}

func (workbook *Workbook) open(name string) (io.ReadCloser, error) {
	part, err := workbook.archive.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open part: %w", errors.Join(ErrMissingPart, err))
	}
	return part, nil
}

func (workbook *Workbook) readSharedStrings() (values []string, err error) {
	var part io.ReadCloser
	part, err = workbook.open("xl/sharedStrings.xml")
	if errors.Is(err, ErrMissingPart) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, part.Close()) }()

	decoder := xml.NewDecoder(part)
	for {
		token, tokenErr := decoder.Token()
		if errors.Is(tokenErr, io.EOF) {
			return values, nil
		}
		if tokenErr != nil {
			return nil, fmt.Errorf("read shared strings: %w", tokenErr)
		}
		start, isStart := token.(xml.StartElement)
		if !isStart || start.Name.Local != "si" {
			continue
		}
		var text richText
		if err = decoder.DecodeElement(&text, &start); err != nil {
			return nil, fmt.Errorf("decode shared string: %w", err)
		}
		values = append(values, text.String())
	}
}

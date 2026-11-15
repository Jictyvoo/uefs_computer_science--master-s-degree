package main

import (
	"errors"
	"testing"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal"
)

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, isSet := values[key]
		return value, isSet
	}
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		env     map[string]string
		want    config
		wantErr error
		wantAny bool
	}{
		{
			"defaults",
			[]string{"-review", "https://parsif.al/o/r/", "-csv", "in.csv"},
			map[string]string{"PARSIFAL_USERNAME": "ana", "PARSIFAL_PASSWORD": "pw"},
			config{
				ReviewURL: "https://parsif.al/o/r/", CSVPath: "in.csv", Mode: parsifal.ModePreview, Timeout: time.Minute,
				Format: parsifal.Format{
					Delimiter: ',', ArticleID: "parsifal_id", Title: "title", DOI: "doi", Status: "status",
					Criterion: "exclusion_criterion", Comment: "justification",
				},
				Credentials: parsifal.Credentials{Username: "ana", Password: "pw"},
			},
			nil, false,
		},
		{
			"custom columns",
			[]string{
				"-review", "u", "-csv", "c", "-apply", "-delimiter", ";", "-timeout", "5s", "-report", "out.csv",
				"-id-column", "", "-title-column", "T\u00edtulo", "-doi-column", "DOI", "-status-column", "Status final",
				"-criterion-column", "Crit\u00e9rio", "-comment-column", "Justificativa",
			},
			map[string]string{"PARSIFAL_SESSIONID": "abc"},
			config{
				ReviewURL: "u", CSVPath: "c", ReportPath: "out.csv", Mode: parsifal.ModeApply, Timeout: 5 * time.Second,
				Format: parsifal.Format{
					Delimiter: ';', Title: "T\u00edtulo", DOI: "DOI", Status: "Status final",
					Criterion: "Crit\u00e9rio", Comment: "Justificativa",
				},
				Credentials: parsifal.Credentials{SessionID: "abc"},
			},
			nil, false,
		},
		{"missing review", []string{"-csv", "c"}, nil, config{}, ErrMissingFlag, false},
		{"missing csv", []string{"-review", "u"}, nil, config{}, ErrMissingFlag, false},
		{"long delimiter", []string{"-review", "u", "-csv", "c", "-delimiter", ";;"}, nil, config{}, ErrInvalidDelimiter, false},
		{"unknown flag", []string{"-force"}, nil, config{}, nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := loadConfig(testCase.args, lookupFrom(testCase.env))
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("loadConfig() = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("loadConfig() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

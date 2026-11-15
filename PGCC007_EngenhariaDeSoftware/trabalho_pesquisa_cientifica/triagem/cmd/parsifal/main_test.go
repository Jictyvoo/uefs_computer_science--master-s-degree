package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal/parsifaltest"
)

const testCSV = "parsifal_id,title,doi,status,exclusion_criterion,justification\n" +
	",Mapping Study,10.1/a,Accepted,,fits\n" +
	",Tool Paper,10.1/b,Rejected,N\u00e3o \u00e9 um estudo secund\u00e1rio,tool\n" +
	",Already Done,10.1/c,Rejected,,\n" +
	",Nowhere,10.1/z,Accepted,,\n"

func newServer(t *testing.T) *parsifaltest.Server {
	t.Helper()
	return parsifaltest.New(t, []parsifaltest.Article{
		{ID: "1", Title: "Mapping Study", DOI: "10.1/a", Status: "U"},
		{ID: "2", Title: "Tool Paper", DOI: "10.1/b", Status: "U"},
		{ID: "3", Title: "Already Done", DOI: "10.1/c", Status: "R", CriterionID: "21"},
	}, []parsifaltest.Criterion{
		{ID: "10", Label: "Estudo secundario em ES", IsInclusion: true},
		{ID: "21", Label: "N\u00e3o \u00e9 um estudo secund\u00e1rio"},
	})
}

func writeCSV(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "decisions.csv")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	return path
}

func TestRun(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		extra      []string
		env        map[string]string
		wantOutput []string
		wantSaves  int
	}{
		{
			"preview with password",
			nil,
			map[string]string{"PARSIFAL_USERNAME": parsifaltest.Username, "PARSIFAL_PASSWORD": parsifaltest.Password},
			[]string{
				"4 csv lines, 3 review articles, mode preview",
				"line 2\twould-update\t1\tUnclassified -> Accepted / Estudo secundario em ES\tMapping Study",
				"line 5\tnot-found",
				"not-found     1\nunchanged     1\nwould-update  2\n",
			},
			0,
		},
		{
			"apply with session",
			[]string{"-apply"},
			map[string]string{"PARSIFAL_SESSIONID": parsifaltest.SessionID},
			[]string{"mode apply", "line 3\tupdated\t2", "updated       2\n"},
			2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			server := newServer(t)
			reportPath := filepath.Join(t.TempDir(), "report.csv")
			var output strings.Builder
			args := append([]string{
				"-review", server.ReviewURL(), "-csv", writeCSV(t, testCSV), "-report", reportPath,
			}, testCase.extra...)
			err := run(t.Context(), invocation{
				args: args, lookupEnv: lookupFrom(testCase.env), stdout: &output, transport: server.Transport(),
			})
			if err != nil {
				t.Fatalf("run() = %v", err)
			}
			for _, want := range testCase.wantOutput {
				if !strings.Contains(output.String(), want) {
					t.Fatalf("output misses %q:\n%s", want, output.String())
				}
			}
			if server.Saves() != testCase.wantSaves {
				t.Fatalf("saves = %d, want %d", server.Saves(), testCase.wantSaves)
			}
			report, err := os.ReadFile(reportPath)
			if err != nil {
				t.Fatalf("read report: %v", err)
			}
			if lines := strings.Count(string(report), "\n"); lines != 5 {
				t.Fatalf("report lines = %d, want 5", lines)
			}
		})
	}
}

func TestRunFailures(t *testing.T) {
	t.Parallel()

	server := newServer(t)
	csvPath := writeCSV(t, testCSV)
	session := map[string]string{"PARSIFAL_SESSIONID": parsifaltest.SessionID}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	testCases := []struct {
		name    string
		ctx     context.Context
		args    []string
		env     map[string]string
		wantErr error
		wantAny bool
	}{
		{"missing flags", t.Context(), nil, session, ErrMissingFlag, false},
		{"missing csv file", t.Context(), []string{"-review", server.ReviewURL(), "-csv", "absent.csv"}, session, nil, true},
		{
			"bad csv", t.Context(),
			[]string{"-review", server.ReviewURL(), "-csv", writeCSV(t, "title\nA\n")},
			session, parsifal.ErrMissingColumn, false,
		},
		{
			"bad review url", t.Context(),
			[]string{"-review", server.URL + "/only/", "-csv", csvPath},
			session, parsifal.ErrInvalidReviewURL, false,
		},
		{
			"wrong password", t.Context(),
			[]string{"-review", server.ReviewURL(), "-csv", csvPath},
			map[string]string{"PARSIFAL_USERNAME": parsifaltest.Username, "PARSIFAL_PASSWORD": "x"},
			parsifal.ErrLoginFailed, false,
		},
		{
			"interrupted", cancelled,
			[]string{"-review", server.ReviewURL(), "-csv", csvPath},
			session, context.Canceled, false,
		},
		{
			"report in missing directory", t.Context(),
			[]string{"-review", server.ReviewURL(), "-csv", csvPath, "-report", filepath.Join(t.TempDir(), "x", "r.csv")},
			session, nil, true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			err := run(testCase.ctx, invocation{
				args: testCase.args, lookupEnv: lookupFrom(testCase.env), stdout: &strings.Builder{},
				transport: server.Transport(),
			})
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("run() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

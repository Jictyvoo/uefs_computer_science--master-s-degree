package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func TestExecute(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	testCases := []struct {
		name        string
		mode        kit.Mode
		parent      string
		rows        [][]string
		existing    bool
		wantOut     string
		wantWritten bool
		isFailure   bool
	}{
		{
			name:    "plan prints without writing",
			mode:    kit.ModePlan,
			parent:  dir,
			rows:    [][]string{{"a"}, {"1"}, {"2"}},
			wantOut: "rows=2\nfiles=1 overwrite=0 rows=2 written=0\n",
		},
		{
			name:        "apply writes",
			mode:        kit.ModeApply,
			parent:      dir,
			rows:        [][]string{{"a"}, {"1"}},
			wantOut:     "rows=1\nfiles=1 overwrite=0 rows=1 written=1\n",
			wantWritten: true,
		},
		{
			name:        "plan counts the target that exists",
			mode:        kit.ModePlan,
			parent:      dir,
			rows:        [][]string{{"a"}, {"1"}},
			existing:    true,
			wantOut:     "rows=1\nfiles=1 overwrite=1 rows=1 written=0\n",
			wantWritten: true,
		},
		{
			name:        "apply counts the target it replaces",
			mode:        kit.ModeApply,
			parent:      dir,
			rows:        [][]string{{"a"}, {"1"}},
			existing:    true,
			wantOut:     "rows=1\nfiles=1 overwrite=1 rows=1 written=1\n",
			wantWritten: true,
		},
		{
			name:      "apply failure",
			mode:      kit.ModeApply,
			parent:    blocker,
			rows:      [][]string{{"a"}},
			isFailure: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			target := filepath.Join(testCase.parent, filepath.Base(t.Name())+".csv")
			if testCase.existing {
				if err := os.WriteFile(target, []byte("old\n"), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}
			var out bytes.Buffer
			err := execute(testCase.mode, &out, []table.Output{{Path: target, Rows: testCase.rows}})
			if testCase.isFailure != (err != nil) {
				t.Fatalf("execute() err = %v, want failure %v", err, testCase.isFailure)
			}
			if err != nil {
				return
			}
			if want := "file=" + target + " " + testCase.wantOut; out.String() != want {
				t.Fatalf("output = %q, want %q", out.String(), want)
			}
			_, statErr := os.Stat(target)
			if wrote := !errors.Is(statErr, os.ErrNotExist); wrote != testCase.wantWritten {
				t.Fatalf("file written = %v, want %v", wrote, testCase.wantWritten)
			}
		})
	}
}

var errPlanner = errors.New("planner failed")

func fixedPlanner(name string) planner {
	return func(root string) ([]table.Output, error) {
		return []table.Output{{Path: filepath.Join(root, name), Rows: [][]string{{"a"}, {"1"}}}}, nil
	}
}

func failingPlanner(string) ([]table.Output, error) {
	return nil, errPlanner
}

func TestPlanStages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		root      string
		planners  []planner
		wantFiles []string
		wantErr   error
	}{
		{
			name:      "outputs keep the planner order",
			root:      "base",
			planners:  []planner{fixedPlanner("first.csv"), fixedPlanner("second.csv")},
			wantFiles: []string{filepath.Join("base", "first.csv"), filepath.Join("base", "second.csv")},
		},
		{name: "no planners", root: "base"},
		{name: "root required", root: "", planners: []planner{fixedPlanner("a.csv")}, wantErr: kit.ErrUsage},
		{
			name:     "planner failure stops the plan",
			root:     "base",
			planners: []planner{fixedPlanner("a.csv"), failingPlanner},
			wantErr:  errPlanner,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			outputs, err := planStages(testCase.root, testCase.planners)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("planStages() err = %v, want %v", err, testCase.wantErr)
			}
			var got []string
			for _, output := range outputs {
				got = append(got, output.Path)
			}
			if !slices.Equal(got, testCase.wantFiles) {
				t.Fatalf("planStages() paths = %q, want %q", got, testCase.wantFiles)
			}
		})
	}
}

func TestStageCommandPlanThenApply(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(root, "out.csv")
	command := stageCommand("stage", "test stage", fixedPlanner("out.csv"))
	args := []string{"stage", "-dados", root}

	var planOut bytes.Buffer
	if code := kit.Main(context.Background(), args, kit.Streams{Out: &planOut, Err: &planOut}, command); code != 0 {
		t.Fatalf("plan code = %d, output %q", code, planOut.String())
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("plan wrote the file: %v", err)
	}
	wantPlan := "file=" + target + " rows=1\nfiles=1 overwrite=0 rows=1 written=0\n"
	if planOut.String() != wantPlan {
		t.Fatalf("plan output = %q, want %q", planOut.String(), wantPlan)
	}

	var applyOut bytes.Buffer
	if code := kit.Main(context.Background(), append(args, "--apply"), kit.Streams{Out: &applyOut, Err: &applyOut}, command); code != 0 {
		t.Fatalf("apply code = %d, output %q", code, applyOut.String())
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("apply did not write the file: %v", err)
	}
	wantApply := "file=" + target + " rows=1\nfiles=1 overwrite=0 rows=1 written=1\n"
	if applyOut.String() != wantApply {
		t.Fatalf("apply output = %q, want %q", applyOut.String(), wantApply)
	}

	var replanOut bytes.Buffer
	if code := kit.Main(context.Background(), args, kit.Streams{Out: &replanOut, Err: &replanOut}, command); code != 0 {
		t.Fatalf("replan code = %d, output %q", code, replanOut.String())
	}
	wantReplan := "file=" + target + " rows=1\nfiles=1 overwrite=1 rows=1 written=0\n"
	if replanOut.String() != wantReplan {
		t.Fatalf("replan output = %q, want %q", replanOut.String(), wantReplan)
	}
}

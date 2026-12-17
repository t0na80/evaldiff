package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsAcceptsThresholdAfterPaths(t *testing.T) {
	opts, err := parseArgs([]string{"base.json", "new.json", "--threshold", "0.05", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.basePath != "base.json" || opts.newPath != "new.json" {
		t.Fatalf("paths not parsed: %+v", opts)
	}
	if opts.threshold != 0.05 {
		t.Fatalf("threshold = %v, want 0.05", opts.threshold)
	}
	if !opts.asJSON {
		t.Fatal("json flag not parsed")
	}
}

func TestCompareFlagsRegressionsAndMissingCases(t *testing.T) {
	base := Run{Cases: []Case{
		{ID: "a", Score: 0.9},
		{ID: "b", Score: 0.8},
		{ID: "c", Score: 0.7},
	}}
	fresh := Run{Cases: []Case{
		{ID: "a", Score: 0.89},
		{ID: "b", Score: 0.7},
		{ID: "d", Score: 0.5},
	}}
	report := Compare(base, fresh, 0.02)
	if report.Compared != 2 {
		t.Fatalf("compared = %d, want 2", report.Compared)
	}
	if report.Regressions != 1 {
		t.Fatalf("regressions = %d, want 1", report.Regressions)
	}
	if len(report.MissingInNew) != 1 || report.MissingInNew[0] != "c" {
		t.Fatalf("missing in new = %v", report.MissingInNew)
	}
	if len(report.MissingInBase) != 1 || report.MissingInBase[0] != "d" {
		t.Fatalf("missing in base = %v", report.MissingInBase)
	}
}

func TestWriteTextShowsRegressedCase(t *testing.T) {
	report := Report{
		Threshold:    0.02,
		Compared:     1,
		Regressions:  1,
		MissingInNew: []string{"c"},
		Cases: []CaseDiff{
			{ID: "b", Base: 0.8, New: 0.7, Delta: -0.1, Regressed: true},
		},
	}
	var out bytes.Buffer
	if err := WriteText(&out, report); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "REGRESSED b: 0.8000 -> 0.7000") {
		t.Fatalf("missing regression line: %q", text)
	}
	if !strings.Contains(text, "missing in new: c") {
		t.Fatalf("missing missing-case line: %q", text)
	}
}

func TestLoadRunRejectsDuplicateIDs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "run.json")
	data := []byte(`{"cases":[{"id":"a","score":0.1},{"id":"a","score":0.2}]}`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRun(path); err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestRunReturnsRegressionError(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.json")
	newPath := filepath.Join(dir, "new.json")
	if err := os.WriteFile(basePath, []byte(`{"cases":[{"id":"a","score":0.9}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, []byte(`{"cases":[{"id":"a","score":0.8}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := run([]string{basePath, newPath, "--fail-on-regression"}, &out)
	if !errors.Is(err, errRegression) {
		t.Fatalf("run error = %v, want errRegression", err)
	}
}

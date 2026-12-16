package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
)

type Case struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

type Run struct {
	Name  string `json:"name,omitempty"`
	Cases []Case `json:"cases"`
}

type CaseDiff struct {
	ID        string  `json:"id"`
	Base      float64 `json:"base"`
	New       float64 `json:"new"`
	Delta     float64 `json:"delta"`
	Regressed bool    `json:"regressed"`
}

type Report struct {
	BaseName      string     `json:"base_name,omitempty"`
	NewName       string     `json:"new_name,omitempty"`
	Threshold     float64    `json:"threshold"`
	Compared      int        `json:"compared"`
	Regressions   int        `json:"regressions"`
	MissingInNew  []string   `json:"missing_in_new,omitempty"`
	MissingInBase []string   `json:"missing_in_base,omitempty"`
	Cases         []CaseDiff `json:"cases"`
}

func LoadRun(path string) (Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Run{}, err
	}
	var run Run
	if err := json.Unmarshal(data, &run); err != nil {
		return Run{}, err
	}
	if err := validateRun(run); err != nil {
		return Run{}, err
	}
	return run, nil
}

func validateRun(run Run) error {
	if len(run.Cases) == 0 {
		return fmt.Errorf("run has no cases")
	}
	seen := make(map[string]bool, len(run.Cases))
	for i, item := range run.Cases {
		if item.ID == "" {
			return fmt.Errorf("case %d has empty id", i)
		}
		if seen[item.ID] {
			return fmt.Errorf("duplicate case id %q", item.ID)
		}
		if math.IsNaN(item.Score) || math.IsInf(item.Score, 0) {
			return fmt.Errorf("case %q has non-finite score", item.ID)
		}
		seen[item.ID] = true
	}
	return nil
}

func Compare(base, fresh Run, threshold float64) Report {
	report := Report{
		BaseName:  base.Name,
		NewName:   fresh.Name,
		Threshold: threshold,
	}
	baseScores := make(map[string]float64, len(base.Cases))
	newScores := make(map[string]float64, len(fresh.Cases))
	for _, item := range base.Cases {
		baseScores[item.ID] = item.Score
	}
	for _, item := range fresh.Cases {
		newScores[item.ID] = item.Score
	}
	ids := make([]string, 0, len(baseScores)+len(newScores))
	for id := range baseScores {
		ids = append(ids, id)
	}
	for id := range newScores {
		if _, ok := baseScores[id]; !ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		baseScore, inBase := baseScores[id]
		newScore, inNew := newScores[id]
		if !inBase {
			report.MissingInBase = append(report.MissingInBase, id)
			continue
		}
		if !inNew {
			report.MissingInNew = append(report.MissingInNew, id)
			continue
		}
		delta := newScore - baseScore
		regressed := delta < -threshold
		report.Compared++
		if regressed {
			report.Regressions++
		}
		report.Cases = append(report.Cases, CaseDiff{
			ID:        id,
			Base:      baseScore,
			New:       newScore,
			Delta:     delta,
			Regressed: regressed,
		})
	}
	return report
}

func (r Report) HasRegression() bool {
	return r.Regressions > 0
}

func WriteText(w io.Writer, report Report) error {
	if _, err := fmt.Fprintf(w, "compared %d cases; %d regressed (threshold %.4f)\n", report.Compared, report.Regressions, report.Threshold); err != nil {
		return err
	}
	for _, item := range report.Cases {
		if !item.Regressed {
			continue
		}
		if _, err := fmt.Fprintf(w, "REGRESSED %s: %.4f -> %.4f (%+.4f)\n", item.ID, item.Base, item.New, item.Delta); err != nil {
			return err
		}
	}
	if len(report.MissingInNew) > 0 {
		if _, err := fmt.Fprintf(w, "missing in new: %s\n", strings.Join(report.MissingInNew, ", ")); err != nil {
			return err
		}
	}
	if len(report.MissingInBase) > 0 {
		if _, err := fmt.Fprintf(w, "missing in base: %s\n", strings.Join(report.MissingInBase, ", ")); err != nil {
			return err
		}
	}
	return nil
}

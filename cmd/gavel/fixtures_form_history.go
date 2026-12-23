package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

const (
	// formHistoryAnswers is how many distinct answers a form offers for reuse.
	formHistoryAnswers = 10
	// formHistoryRuns bounds how many runs are searched for them, and
	// formHistoryPage how many are listed at a time.
	formHistoryRuns = 200
	formHistoryPage = 25
)

// fixtureFormHistory reads the distinct values earlier runs under stateRoot
// answered a fixture form with, newest first.
func fixtureFormHistory(stateRoot string) func(testui.FormHistoryRequest) ([]testui.FormAnswers, error) {
	return func(req testui.FormHistoryRequest) ([]testui.FormAnswers, error) {
		var answers []testui.FormAnswers
		seen := map[string]bool{}
		file, before := absoluteFixtureFile(req.File, stateRoot), ""
		for searched := 0; searched < formHistoryRuns; searched += formHistoryPage {
			runs, err := snapshots.ListRuns(stateRoot, snapshots.ListRunsOptions{Before: before, Limit: formHistoryPage})
			if err != nil {
				return nil, err
			}
			for _, run := range runs {
				if before == "" || run.RunID < before {
					before = run.RunID
				}
				values, err := formAnswersOf(stateRoot, run, testui.FormHistoryRequest{File: file, Step: req.Step})
				if err != nil {
					return nil, err
				}
				if len(values) == 0 {
					continue
				}
				key, err := json.Marshal(values)
				if err != nil {
					return nil, fmt.Errorf("compare the answers of run %s: %w", run.RunID, err)
				}
				if seen[string(key)] {
					continue
				}
				seen[string(key)] = true
				answers = append(answers, testui.FormAnswers{RunID: run.RunID, Started: run.Started, Values: values})
				if len(answers) == formHistoryAnswers {
					return answers, nil
				}
			}
			if len(runs) < formHistoryPage {
				break
			}
		}
		return answers, nil
	}
}

// formAnswersOf is what run answered the form with, nil when it did not. The
// summary's fixture files, which the index holds, spare reading the snapshots
// of runs of other fixtures.
func formAnswersOf(stateRoot string, run snapshots.RunInfo, req testui.FormHistoryRequest) (map[string]any, error) {
	if !slices.ContainsFunc(run.FixtureFiles, func(file string) bool { return filepath.Base(file) == filepath.Base(req.File) }) {
		return nil, nil
	}
	snapshot, err := snapshots.LoadRun(stateRoot, run.RunID)
	if err != nil {
		return nil, err
	}
	// A run names its files relative to where it was invoked.
	dir := stateRoot
	if snapshot.Metadata != nil && snapshot.Metadata.Rerun != nil {
		dir = snapshot.Metadata.Rerun.Cwd
	}
	forms, err := formPrefill(snapshot.Tests, dir)
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", run.RunID, err)
	}
	return forms[req.File][req.Step], nil
}

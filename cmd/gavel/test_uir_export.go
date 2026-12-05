package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/uirexport"
	"github.com/flanksource/gavel/testrunner/uirplan"
)

type testUIRExport struct {
	started     time.Time
	ready       bool
	coverDir    string
	tests       []parsers.Test
	inputs      string
	provenance  uirexport.Provenance
	environment map[string]string
	inventory   uirplan.InventoryResult
	plan        uirplan.Response
	planValid   bool
}

func (e *testUIRExport) prepare(opts *testrunner.RunOptions) error {
	if opts.UIRExport == "" {
		return nil
	}
	e.ready = true
	// Record the code and digest the inputs before the tests can change them.
	var err error
	e.provenance, err = uirexport.CaptureProvenance(opts.WorkDir, opts.UIRExport)
	if err != nil {
		if !opts.UIRSkip {
			return fmt.Errorf("--uir-export: %w", err)
		}
		logger.Warnf("--uir-skip identity capture failed open; running the ordinary full test command without export: %v", err)
		e.ready = false
		opts.UIRRunAll = true
	}
	if e.ready {
		e.inputs, err = uirexport.InputsDigest(opts.WorkDir, opts.Tags, opts.UIRExport)
		if err != nil {
			if !opts.UIRSkip {
				return fmt.Errorf("--uir-export: %w", err)
			}
			logger.Warnf("--uir-skip input inventory failed open; running the ordinary full test command without export: %v", err)
			e.ready = false
			opts.UIRRunAll = true
		}
	}
	if opts.UIRSkip && e.ready {
		e.planRun(opts)
	}
	e.coverDir, err = os.MkdirTemp("", "gavel-uir-cover-")
	if err != nil {
		return err
	}
	opts.CoverDir, opts.ResultsOut = e.coverDir, &e.tests
	return nil
}

func (e *testUIRExport) close() {
	if e.coverDir == "" {
		return
	}
	if err := safefs.SafeRemove(e.coverDir, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
		logger.Warnf("remove %s: %v", e.coverDir, err)
	}
}

func (e *testUIRExport) planRun(opts *testrunner.RunOptions) {
	var planErr error
	if e.environment, planErr = uirexport.Environment(opts.WorkDir, "-tags="+strings.Join(opts.Tags, ",")); planErr == nil {
		e.environment["gavel.timeout"] = opts.Timeout.String()
		e.environment["gavel.test_timeout"] = opts.TestTimeout.String()
		e.inventory, planErr = uirplan.Inventory(opts.WorkDir, opts.Tags)
	}
	e.inputs = uirplan.InputsDigest(e.inputs, opts.UIRInputContext)
	if planErr == nil {
		request := uirplan.Request{Version: uirplan.ContractVersion, Environment: e.environment, InputsDigest: e.inputs,
			InputContext: opts.UIRInputContext, Inventory: e.inventory.Tests}
		uirplan.Provenance(&request, e.provenance)
		e.plan, planErr = uirplan.Execute(opts.Context, opts.UIRBinary, opts.WorkDir, request)
	}
	current, captureErr := uirexport.CaptureProvenance(opts.WorkDir, opts.UIRExport)
	filesDigest, digestErr := uirexport.InputsDigest(opts.WorkDir, opts.Tags, opts.UIRExport)
	if planErr == nil && (captureErr != nil || digestErr != nil || current != e.provenance || uirplan.InputsDigest(filesDigest, opts.UIRInputContext) != e.inputs) {
		planErr = errors.Join(captureErr, digestErr, fmt.Errorf("indexed inputs changed between planning and execution"))
	}
	if planErr != nil {
		logger.Warnf("--uir-skip planning failed open; running the ordinary full test command: %v", planErr)
		opts.UIRRunAll = true
		if captureErr == nil && digestErr == nil {
			e.provenance = current
			e.inputs = uirplan.InputsDigest(filesDigest, opts.UIRInputContext)
		}
		return
	}
	e.planValid = true
	if len(e.plan.Skippable) > 0 {
		opts.UIRSkippable = map[string][]string{}
		for _, target := range e.inventory.Targets {
			opts.UIRSkippable[target] = nil
		}
		skippable := map[string]bool{}
		for _, id := range e.plan.Skippable {
			skippable[id] = true
		}
		for _, test := range e.inventory.Tests {
			if skippable[test.ID] {
				opts.UIRSkippable[test.Target] = append(opts.UIRSkippable[test.Target], test.Name)
			}
		}
		opts.UIRAllowEmpty = true
	} else {
		opts.UIRRunAll = true
	}
	logger.Infof("UIR plan %s: %d of %d ordinary Go tests skippable", e.plan.Mode, len(e.plan.Skippable), len(e.inventory.Tests))
}

func (e *testUIRExport) verify(runOpts, fallbackOpts testrunner.RunOptions, result *testCommandResult, rerunUpdates func(testrunner.RunOptions) chan<- []parsers.Test) {
	if !runOpts.UIRSkip || !e.planValid || !e.ready {
		return
	}
	current, identityErr := uirexport.CaptureProvenance(runOpts.WorkDir, runOpts.UIRExport)
	filesDigest, inputsErr := uirexport.InputsDigest(runOpts.WorkDir, runOpts.Tags, runOpts.UIRExport)
	if identityErr == nil && inputsErr == nil && current == e.provenance && uirplan.InputsDigest(filesDigest, runOpts.UIRInputContext) == e.inputs {
		e.importVerified(runOpts, result.finished)
		return
	}

	verificationErr := errors.Join(identityErr, inputsErr, fmt.Errorf("indexed or declared file inputs changed during execution"))
	logger.Warnf("--uir-skip evidence invalidated; no affected-test baseline was imported: %v", verificationErr)
	e.ready = false
	if len(e.plan.Skippable) == 0 || result.err != nil || result.summary.Failed > 0 {
		return
	}
	logger.Warnf("--uir-skip rerunning the ordinary full test command because the successful partial result is no longer safe to accept")
	result.summary = parsers.TestSummary{}
	e.tests = nil
	fallbackOpts.UIRRunAll = true
	fallbackOpts.UIRSkippable = nil
	fallbackOpts.UIRAllowEmpty = false
	fallbackOpts.CoverDir = ""
	fallbackOpts.ResultsOut = nil
	fallbackOpts.SummaryOut = &result.summary
	fallbackOpts.Updates = rerunUpdates(fallbackOpts)
	result.value, result.err = testrunner.Run(fallbackOpts)
	result.finished = time.Now().UTC()
}

func (e *testUIRExport) importVerified(opts testrunner.RunOptions, finished time.Time) {
	selection := "full"
	if len(e.plan.Skippable) > 0 {
		selection = "partial"
	}
	metadata := uirRunMetadata{Environment: e.environment, SelectionMode: selection, InventoryDigest: e.plan.InventoryDigest,
		Complete:         completedUIRSelection(opts.WorkDir, e.inventory.Tests, e.plan.Skippable, e.tests),
		IdentityVerified: true, PlanID: e.plan.PlanID, Inventory: e.inventory.Tests}
	if err := writeUIRExport(opts, e.tests, e.inputs, e.provenance, e.started, finished, metadata); err != nil {
		logger.Warnf("--uir-skip could not write verified execution evidence; test status is unchanged and no baseline was imported: %v", err)
	} else if err := importUIRRun(opts.Context, opts.UIRBinary, opts.WorkDir, opts.UIRExport); err != nil {
		logger.Warnf("--uir-skip could not import verified execution evidence; test status is unchanged and no baseline was imported: %v", err)
	}
}

func (e *testUIRExport) writeUnplanned(opts testrunner.RunOptions, finished time.Time) error {
	if opts.UIRExport == "" {
		return nil
	}
	if !e.ready {
		logger.Warnf("--uir-export: safe input identity was unavailable; %s not written", opts.UIRExport)
		return nil
	}
	if opts.UIRSkip && e.planValid {
		return nil
	}
	if len(e.tests) == 0 {
		logger.Warnf("--uir-export: no tests ran; %s not written", opts.UIRExport)
		return nil
	}
	return writeUIRExport(opts, e.tests, e.inputs, e.provenance, e.started, finished, uirRunMetadata{})
}

// writeUIRExport writes the run's flat results, with the coverage its go test batches profiled into
// opts.CoverDir, as the `uir tests import` file --uir-export names.
type uirRunMetadata struct {
	Environment      map[string]string
	SelectionMode    string
	InventoryDigest  string
	Complete         bool
	IdentityVerified bool
	PlanID           string
	Inventory        []uirplan.Test
}

func completedUIRSelection(root string, inventory []uirplan.Test, skippable []string, results []parsers.Test) bool {
	skipped := map[string]bool{}
	for _, id := range skippable {
		skipped[id] = true
	}
	terminal := map[string]bool{}
	for _, result := range results {
		rootResult := result.WorkDir == "" || filepath.Clean(result.WorkDir) == filepath.Clean(root)
		if rootResult && (result.Failed || result.Aborted) {
			return false
		}
		if rootResult && (result.Passed || result.Skipped) && !result.Failed && !result.Aborted && !strings.Contains(result.Name, "/") {
			terminal[result.Package+"\x00"+result.Name] = true
		}
	}
	for _, test := range inventory {
		if !skipped[test.ID] && !terminal[test.Package+"\x00"+test.Name] {
			return false
		}
	}
	return true
}

func writeUIRExport(opts testrunner.RunOptions, tests []parsers.Test, inputsDigest string, provenance uirexport.Provenance, started, finished time.Time, metadata uirRunMetadata) error {
	profiles, err := filepath.Glob(filepath.Join(opts.CoverDir, "batch-*.out"))
	if err != nil {
		return err
	}
	options := uirexport.Options{
		WorkDir: opts.WorkDir, InputsDigest: inputsDigest, Provenance: provenance,
		StartedAt: started, FinishedAt: finished, CoverProfiles: profiles, CoverDir: opts.CoverDir,
		Environment: metadata.Environment, SelectionMode: metadata.SelectionMode, InventoryDigest: metadata.InventoryDigest,
		Complete: metadata.Complete, IdentityVerified: metadata.IdentityVerified, PlanID: metadata.PlanID,
	}
	if metadata.SelectionMode != "" {
		options.ContractVersion = uirexport.ContractVersion
		for _, test := range metadata.Inventory {
			options.Inventory = append(options.Inventory, uirexport.InventoryTest{
				ID: test.ID, Framework: test.Framework, Package: test.Package, Suite: test.Suite,
				Name: test.Name, File: test.File, Line: test.Line,
			})
		}
	}
	if opts.UIRTestCoverage {
		options.CoverTest = func(test parsers.Test, profile string) error {
			return testrunner.CoverTest(opts, test, profile)
		}
	}
	imported, err := uirexport.Build(tests, options)
	if err != nil {
		return err
	}
	if err := uirexport.Write(opts.UIRExport, imported); err != nil {
		return err
	}
	logger.Infof("Wrote %d tests for `uir tests import` to %s", len(imported.Runs[0].Tests), opts.UIRExport)
	return nil
}

func importUIRRun(ctx context.Context, binary, workDir, path string) error {
	if binary == "" {
		binary = "uir"
	}
	command := exec.CommandContext(ctx, binary, "--format", "json", "tests", "import", path, "--location", workDir)
	command.Dir = workDir
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("uir tests import: %w: %s", err, strings.TrimSpace(string(output)))
	}
	logger.Infof("Imported UIR test run")
	return nil
}

package provision

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/flanksource/commons/xdg"

	"github.com/flanksource/commons/text"
)

// runnerHashScript prints "missing" when path is not a file, else its sha256
// with whichever of sha256sum (Linux) and shasum -a 256 (macOS) exists.
func runnerHashScript(path string) string {
	p := shellQuote(path)
	return `if [ ! -f ` + p + ` ]; then echo missing; ` +
		`elif command -v sha256sum >/dev/null 2>&1; then sha256sum ` + p + `; ` +
		`elif command -v shasum >/dev/null 2>&1; then shasum -a 256 ` + p + `; ` +
		`else echo "neither sha256sum nor shasum is installed" >&2; exit 3; fi`
}

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// parseRunnerHash reads runnerHashScript's output; "" is a runner without the binary.
func parseRunnerHash(path, out string) (string, error) {
	trimmed := strings.TrimSpace(out)
	if trimmed == "missing" {
		return "", nil
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 || !sha256Hex.MatchString(fields[0]) {
		return "", fmt.Errorf("unexpected sha256 output from the runner for %s: %q", path, out)
	}
	return fields[0], nil
}

// FileSHA256 is the hex sha256 of the file at path.
func FileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("runner binary: %w", err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("runner binary %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// runnerSHA256 is the sha256 of the runner's installed gavel, "" when it has none.
func (s *session) runnerSHA256(ctx context.Context) (string, error) {
	return RunnerSHA256(ctx, sshExecer{ssh: s.read}, s.bin)
}

// localSHA256 is the sha256 of the obtained binary. A dry run neither builds
// nor downloads, so a binary not there yet is "".
func (s *session) localSHA256() (string, error) {
	if _, err := os.Stat(s.binary.Path); s.dryRun && errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return FileSHA256(s.binary.Path)
}

// buildStep obtains the gavel binary for the runner's platform: --binary as
// is, a cross-build of the gavel checkout, or the release download. It runs
// whenever the binary step does, which uploads what it obtained.
func (s *session) buildStep(opts BinaryOptions) step {
	return step{name: StepBuild, title: "build gavel for the runner", run: func(ctx context.Context, res *StepResult) error {
		if opts.CacheDir == "" {
			dir, err := xdg.CacheDir("gavel", "runner-bin")
			if err != nil {
				return err
			}
			opts.CacheDir = dir
		}
		opts.WorkDir, opts.BaseURL = s.p.WorkDir, s.p.BaseURL
		opts.LocalVersion, opts.HTTPClient, opts.Runner, opts.DryRun = s.p.LocalVersion, s.p.HTTPClient, s.ssh.Runner, s.dryRun
		opts.Task = s.task
		binary, err := Obtain(ctx, s.platform, opts)
		if err != nil {
			return err
		}
		s.binary = binary
		platform := s.platform.OS + "/" + s.platform.Arch
		switch {
		case binary.Source == SourceFlag:
			return res.unchanged("using --binary " + binary.Path)
		case binary.Source == SourceRelease && binary.Cached:
			return res.unchanged("release " + binary.Tag + " for " + platform + " is cached at " + binary.Path)
		case binary.Source == SourceRelease:
			return res.changed(s.did("downloaded ", "download ") + binary.URL + " to " + binary.Path)
		}
		return res.changed(s.did("built ", "build ") + binary.Path + " for " + platform)
	}}
}

// binaryStep uploads the binary the build step obtained, only when the
// runner's installed gavel is not byte-identical.
func (s *session) binaryStep() step {
	return step{name: StepBinary, title: "upload gavel to " + s.ssh.Target.String(), run: func(ctx context.Context, res *StepResult) error {
		if s.unchecked != "" {
			return s.upload(ctx, res, "upload "+s.binary.Path+s.notChecked())
		}
		s.task.SetDescription("compare with the runner's gavel at " + s.bin)
		runnerSum, err := s.runnerSHA256(ctx)
		if err != nil {
			return err
		}
		if runnerSum == "" {
			s.uncheckInDryRun("the runner has no gavel at " + s.bin + " yet")
			return s.upload(ctx, res, "the runner has no gavel at "+s.bin)
		}
		localSum, err := s.localSHA256()
		if err != nil {
			return err
		}
		if localSum == runnerSum {
			return res.unchanged(fmt.Sprintf("the runner's gavel at %s matches %s (sha256 %s)", s.bin, s.binary.Path, runnerSum[:12]))
		}
		s.uncheckInDryRun("the runner's gavel at " + s.bin + " would be replaced")
		return s.upload(ctx, res, fmt.Sprintf("the runner's gavel at %s differs from %s (sha256 %s, local %s)", s.bin, s.binary.Path, runnerSum[:12], shortSum(localSum)))
	}}
}

// uncheckInDryRun makes a dry run plan the later runner steps statically: they
// would run against a gavel that is not on the runner yet.
func (s *session) uncheckInDryRun(why string) {
	if s.dryRun {
		s.unchecked = why
	}
}

func shortSum(sum string) string {
	if sum == "" {
		return "not built yet"
	}
	return sum[:12]
}

// upload uploads to ~/.gavel/bin/gavel.new, checks it runs, then swaps it into place.
func (s *session) upload(ctx context.Context, res *StepResult, reason string) error {
	title, err := s.uploadTitle()
	if err != nil {
		return err
	}
	s.task.SetDescription(title)
	dir := path.Join(s.platform.Home, ".gavel", "bin")
	staged := path.Join(dir, "gavel.new")
	commands := [][]string{{"mkdir", "-p", dir}, nil, {staged, "version"}}
	if s.system {
		// A Mac with Apple silicon has no /usr/local/bin until something makes it.
		if s.platform.OS == "darwin" {
			commands = append(commands, []string{"sudo", "-n", "mkdir", "-p", path.Dir(s.bin)})
		}
		commands = append(commands, []string{"sudo", "-n", "install", "-m", "0755", staged, s.bin})
	} else {
		commands = append(commands, []string{"mv", "-f", staged, s.bin})
	}
	for _, argv := range commands {
		if argv == nil {
			err = s.ssh.Upload(ctx, s.binary.Path, staged)
		} else {
			_, err = s.ssh.Exec(ctx, argv, nil)
		}
		if err != nil {
			return err
		}
	}
	s.binaryChanged = true
	return res.changed(reason)
}

// uploadTitle names the upload with the binary's size; scp in BatchMode
// reports no progress, so the size is all there is to show. A dry run's
// binary may not be built yet.
func (s *session) uploadTitle() (string, error) {
	info, err := os.Stat(s.binary.Path)
	switch {
	case s.dryRun && errors.Is(err, os.ErrNotExist):
		return "upload gavel", nil
	case err != nil:
		return "", fmt.Errorf("runner binary: %w", err)
	}
	return "upload gavel (" + text.HumanizeBytes(info.Size()) + ")", nil
}

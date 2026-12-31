package fixturerun

import (
	"regexp"
	"strconv"
)

// UIOptions is the fixture command a detached run serves: the runner's gavel,
// the fixture file and the private params file, all runner paths.
type UIOptions struct {
	Gavel, Fixture, ParamsFile string
}

// UIArgv runs the fixture with its UI on the runner's loopback alone: the
// port is picked by the UI and announced on its banner (ParseUIPort).
func UIArgv(o UIOptions) []string {
	argv := []string{o.Gavel, "fixtures", "--ui", "--addr", "127.0.0.1"}
	if o.ParamsFile != "" {
		argv = append(argv, "--params", o.ParamsFile)
	}
	return append(argv, o.Fixture)
}

// SuperviseOptions is one detached run: the runner's gavel, the run records
// dir, the run id, the private dir removed once the fixture exits, and the
// fixture command (UIArgv).
type SuperviseOptions struct {
	Gavel, Dir, ID, Private string
	Argv                    []string
}

// StartArgv is the command the host execs on the runner to start a run; it
// returns once the run's UI announced its port, printing the run record.
func StartArgv(o SuperviseOptions) []string { return runArgv("start", o) }

// SuperviseArgv is the command start runs in its own session to supervise
// the fixture command.
func SuperviseArgv(o SuperviseOptions) []string { return runArgv("supervise", o) }

func runArgv(verb string, o SuperviseOptions) []string {
	argv := []string{o.Gavel, Command, verb, "--dir", o.Dir, "--id", o.ID}
	if o.Private != "" {
		argv = append(argv, "--private", o.Private)
	}
	return append(append(argv, "--"), o.Argv...)
}

var uiBanner = regexp.MustCompile(`UI at http://[^\s/?]+:(\d+)`)

// ParseUIPort reads the port a `<title> UI at http://<host>:<port>` banner
// line announces.
func ParseUIPort(line string) (int, bool) {
	match := uiBanner.FindStringSubmatch(line)
	if match == nil {
		return 0, false
	}
	port, err := strconv.Atoi(match[1])
	return port, err == nil
}

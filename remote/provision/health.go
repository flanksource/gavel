package provision

import "fmt"

// Levels of a Health.
const (
	HealthChecking = "checking"
	HealthOK       = "ok"
	HealthWarning  = "warning"
	HealthError    = "error"
)

// Health is whether work can go to a runner, in the words the terminal and the
// dashboard both use.
type Health struct {
	Level   string
	Summary string
}

// Health judges what the runner answered.
func (r StatusRow) Health() Health {
	switch {
	case r.State == StateChecking:
		return Health{HealthChecking, "Checking"}
	case r.Match != "":
		return r.sshHealth()
	case r.State == StateRunning && r.Error != "":
		return Health{HealthWarning, "Running, but its check failed"}
	case (r.State == StateRunning || r.State == StateStopped) && r.Hint != "":
		return Health{HealthWarning, "Started from an old config"}
	case r.State == StateRunning:
		return Health{HealthOK, "Running"}
	case r.State == StateStopped:
		return Health{HealthOK, "Stopped, starts when used"}
	case r.State == StateAbsent:
		return Health{HealthOK, "Not started, starts when used"}
	case r.State == StateConfigured:
		return Health{HealthOK, "Configured, not checked"}
	case r.State == StateError && r.TimedOut:
		return Health{HealthError, "No answer"}
	case r.State == StateError:
		return Health{HealthError, "Check failed"}
	}
	panic(fmt.Sprintf("provision: runner %s has neither a match nor a known state (%q)", r.Name, r.State))
}

func (r StatusRow) sshHealth() Health {
	switch {
	case r.Match == MatchProtocol:
		return Health{HealthError, "Incompatible gavel version"}
	case r.Slots != nil && !r.Authorized:
		return Health{HealthWarning, "Online, but not over ssh"}
	case r.Match == MatchNotAuthorized:
		return Health{HealthError, "Key not accepted"}
	case r.Match == MatchUnreachable:
		return Health{HealthError, "Unreachable"}
	case r.SlotsError != "":
		return Health{HealthWarning, "Online, job slots unknown"}
	case r.Match == MatchVersion:
		return Health{HealthOK, "Online, gavel version differs"}
	case r.Match == MatchOK:
		return Health{HealthOK, "Online"}
	}
	panic(fmt.Sprintf("provision: runner %s has an unknown match %q", r.Name, r.Match))
}

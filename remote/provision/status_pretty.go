package provision

import (
	"cmp"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
)

const (
	statusIndent = "    "
	// minDescription is how much of what a job does is shown however narrow the terminal.
	minDescription = 24
	// minJobID is how much of a job's ID is shown at least.
	minJobID = 8
)

var healthMarkers = map[string][2]string{
	HealthChecking: {"…", "text-muted"},
	HealthOK:       {"✓", "text-green-600"},
	HealthWarning:  {"⚠", "text-yellow-600"},
	HealthError:    {"✗", "text-red-600"},
}

// DetailedStatusReport is a StatusReport that also shows each runner's build,
// platform and addresses.
type DetailedStatusReport StatusReport

func (r DetailedStatusReport) Pretty() api.Text { return StatusReport(r).render(true) }

// Pretty renders a line per runner with the caller's jobs, what is wrong and what
// to do about it beneath.
func (r StatusReport) Pretty() api.Text { return r.render(false) }

func (r StatusReport) render(details bool) api.Text {
	status, name, slots := len("Status"), len("Runner"), len("Slots")
	for _, row := range r {
		status = max(status, utf8.RuneCountInString(row.Health().Summary))
		name = max(name, utf8.RuneCountInString(row.Name))
		slots = max(slots, len(row.Slots.String()))
	}
	line := func(cells ...string) string {
		return strings.TrimRight(fmt.Sprintf("%-*s  %-*s  %-*s  %s", status, cells[0], name, cells[1], slots, cells[2], cells[3]), " ")
	}
	text := clicky.Text("  "+line("Status", "Runner", "Slots", "Queue"), "text-muted")
	for _, row := range r {
		health, queue := row.Health(), ""
		if row.Slots != nil && row.Slots.Queued > 0 {
			queue = fmt.Sprintf("%d waiting", row.Slots.Queued)
		}
		marker := healthMarkers[health.Level]
		text = text.NewLine().Append(marker[0], marker[1]).Append(" " + line(health.Summary, row.Name, row.Slots.String(), queue)).Add(row.beneath(details))
	}
	return text
}

// beneath is the runner's jobs, its problem, its way out, and with details the rest.
func (r StatusRow) beneath(details bool) api.Text {
	text := api.Text{}
	add := func(line, style string) { text = text.NewLine().Append(statusIndent+line, style) }
	for i := range r.Jobs {
		line := r.jobLine(i, details)
		text = text.NewLine().Append(statusIndent).Append(line[0], line[1]).Append(line[2])
	}
	if note := r.otherSlots(); note != "" {
		add(note, "text-muted")
	}
	problem := r.problem()
	if details {
		problem = capital(cmp.Or(r.Error, r.SlotsError))
	}
	if problem != "" {
		add(problem, "text-red-600")
	}
	if r.Hint != "" && (details || r.Unsaved || r.Health().Level != HealthOK) {
		add(r.Hint, "text-muted")
	}
	if details {
		for _, detail := range r.details() {
			add(fmt.Sprintf("%-10s %s", detail[0], detail[1]), "text-muted")
		}
	}
	return text
}

// jobLine is a job's state, that state's style, and the rest of its line. Only
// what it does is shortened to fit the terminal, and not with details.
func (r StatusRow) jobLine(i int, details bool) [3]string {
	job := r.Jobs[i]
	since := job.Created
	if job.Started != nil {
		since = *job.Started
	}
	end := age(time.Since(since))
	if job.Repo != "" {
		end = job.Repo + "  " + end
	}
	if place := job.Place(); place != "" {
		end += ", " + place
	}
	style := "text-blue-600"
	if job.State == JobQueued {
		style = "text-yellow-600"
	}
	start := "  " + r.shortID(i) + "  "
	description := job.Description
	if !details {
		room := api.GetTerminalWidth() - len(statusIndent) - len(JobPreparing) - len(start) - len(end) - 2
		description = shorten(description, max(room, minDescription))
	}
	return [3]string{fmt.Sprintf("%-*s", len(JobPreparing), job.State), style, start + description + "  " + end}
}

// Place is where a queued job is in line, "" when the builder does not say.
func (j BuilderJob) Place() string {
	switch {
	case j.Queue == nil:
		return ""
	case j.Queue.Ahead == 0:
		return "you're next"
	}
	return fmt.Sprintf("%d ahead of you", j.Queue.Ahead)
}

// shortID is the start of a job's ID that no other of the row's jobs has.
func (r StatusRow) shortID(i int) string {
	ids := make([]string, len(r.Jobs))
	for n, job := range r.Jobs {
		ids[n] = job.ID
	}
	return ShortID(ids[i], ids)
}

// ShortID is the start of id that tells it from the other ids.
func ShortID(id string, ids []string) string {
	for n := minJobID; n < len(id); n++ {
		matches := 0
		for _, other := range ids {
			if strings.HasPrefix(other, id[:n]) {
				matches++
			}
		}
		if matches <= 1 {
			return id[:n]
		}
	}
	return id
}

// otherSlots says who has the used slots that none of the listed jobs has.
func (r StatusRow) otherSlots() string {
	if r.Slots == nil {
		return ""
	}
	others := r.Slots.Used
	for _, job := range r.Jobs {
		if job.State != JobQueued {
			others--
		}
	}
	if others <= 0 {
		return ""
	}
	count := "1 slot is"
	if others > 1 {
		count = fmt.Sprintf("%d slots are", others)
	}
	if r.API == "" {
		return count + " in use. Your jobs are only listed for a builder with its API saved"
	}
	return count + " used by others, by another repository or by a workspace being prepared"
}

// problem is why the runner or its slots could not be read, on one short line.
func (r StatusRow) problem() string {
	text := r.Error
	if text == "" {
		text = r.SlotsError
	}
	if strings.HasPrefix(text, "no answer within ") {
		text, _, _ = strings.Cut(text, ": ")
	}
	text, _, _ = strings.Cut(strings.TrimPrefix(text, "remote runner "+r.Name+": "), "\n")
	const more = " (see --details)"
	if room := api.GetTerminalWidth() - len(statusIndent); utf8.RuneCountInString(text) > room {
		text = shorten(text, max(room-len(more), minDescription)) + more
	}
	return capital(text)
}

func (r StatusRow) details() [][2]string {
	build := r.Version
	if build != "" {
		for _, part := range [][2]string{{"commit ", r.Commit}, {"built ", r.Built}} {
			if part[1] != "" {
				build += ", " + part[0] + part[1]
			}
		}
		build += fmt.Sprintf(", protocol %d", r.Protocol)
	}
	var out [][2]string
	for _, detail := range [][2]string{{"kind", r.kind()}, {"gavel", build}, {"platform", r.Platform}, {"sync", r.Sync}, {"url", r.URL}, {"container", r.Ref},
		{"api", r.API}, {"dashboard", cmp.Or(r.DashboardURL(), r.dashboardPort())}} {
		if detail[1] != "" {
			out = append(out, detail)
		}
	}
	return out
}

func (r StatusRow) kind() string {
	switch {
	case r.Kubernetes:
		return r.Kind + " (gavel-proxy on Kubernetes)"
	case r.Proxy:
		return r.Kind + " (gavel-proxy)"
	}
	return r.Kind
}

// DashboardURL is the dashboard an ssh runner's host serves, "" without one.
func (r StatusRow) DashboardURL() string {
	parsed, err := url.Parse(r.URL)
	if r.DashboardPort == 0 || err != nil || parsed.Hostname() == "" {
		return ""
	}
	return "http://" + net.JoinHostPort(parsed.Hostname(), r.dashboardPort())
}

func (r StatusRow) dashboardPort() string {
	if r.DashboardPort == 0 {
		return ""
	}
	return strconv.Itoa(int(r.DashboardPort))
}

// String is the slots in use, "" for a runner without any.
func (s *BuilderSlots) String() string {
	if s == nil {
		return ""
	}
	return fmt.Sprintf("%d of %d", s.Used, s.Limit)
}

func shorten(text string, width int) string {
	if runes := []rune(text); len(runes) > width {
		return string(runes[:width-1]) + "…"
	}
	return text
}

func age(d time.Duration) string {
	switch d = max(d, 0); {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
}

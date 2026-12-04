package doctor

import (
	"fmt"
	"strings"

	"github.com/flanksource/clicky/api"
)

// RunnerReport is one remote runner's doctor report, or why it has none.
type RunnerReport struct {
	Runner string  `json:"runner"`
	URL    string  `json:"url"`
	Report *Report `json:"report,omitempty"`
	Error  string  `json:"error,omitempty"`
}

// RunnerReports is what `gavel remote doctor` reports, one per runner.
type RunnerReports []RunnerReport

// Err names the runners that failed or whose report has problems, or is nil.
func (r RunnerReports) Err() error {
	var failed []string
	for _, runner := range r {
		switch {
		case runner.Error != "":
			failed = append(failed, runner.Runner+": "+runner.Error)
		case runner.Report.Err() != nil:
			failed = append(failed, runner.Runner+": "+runner.Report.Err().Error())
		}
	}
	if len(failed) == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d runner(s) cannot run everything: %s", len(failed), len(r), strings.Join(failed, "; "))
}

// Pretty renders each runner's report under its name and URL.
func (r RunnerReports) Pretty() api.Text {
	text := api.Text{}
	for i, runner := range r {
		if i > 0 {
			text = text.NewLine().NewLine()
		}
		text = text.Append("Runner ", "font-bold").Append(runner.Runner, "font-bold").Space().Append(runner.URL, "text-blue-500").NewLine()
		if runner.Error != "" {
			text = text.Append("  ✗ "+runner.Error, "text-red-600")
			continue
		}
		text = text.Add(runner.Report.Pretty())
	}
	return text
}

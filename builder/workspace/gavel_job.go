package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// DescribeGavelJob is the command line that a job of `gavel __run-job --stdio` stands for, which is the first line of
// that command's input. It leaves out the job's environment, but its arguments can still hold a secret.
func DescribeGavelJob(line []byte) (string, error) {
	var job struct {
		Kind, Focus                                   string
		Paths, Linters, Frameworks, Tags, PassThrough []string
	}
	if err := json.Unmarshal(line, &job); err != nil {
		return "", err
	}
	if job.Kind == "" {
		return "", errors.New("missing kind")
	}
	args := append([]string{"gavel", job.Kind}, job.Paths...)
	for _, option := range []struct {
		name   string
		values []string
	}{{"linters", job.Linters}, {"frameworks", job.Frameworks}, {"tags", job.Tags}} {
		if len(option.values) > 0 {
			args = append(args, "--"+option.name+"="+strings.Join(option.values, ","))
		}
	}
	if job.Focus != "" {
		args = append(args, fmt.Sprintf("--focus=%q", job.Focus))
	}
	if len(job.PassThrough) > 0 {
		args = append(append(args, "--"), job.PassThrough...)
	}
	return strings.Join(args, " "), nil
}

package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// PrepareTitle is what people see of `gavel __prepare`, and of the builder's own preparation.
const PrepareTitle = "Prepare workspace"

// DescribeCommand is a command as people see it: one that gavel runs on a builder by itself is named after what it does.
func DescribeCommand(argv []string) string {
	if len(argv) > 1 && argv[0] == "gavel" {
		switch argv[1] {
		case "__prepare":
			return PrepareTitle
		case "__run-job":
			return "Gavel job"
		}
	}
	return strings.Join(argv, " ")
}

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

package workspace_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/workspace"
)

var _ = DescribeTable("Redact",
	func(text, want string) { Expect(workspace.Redact(text)).To(Equal(want)) },
	Entry("leaves an ordinary command alone", "gavel test ./slots -- -v", "gavel test ./slots -- -v"),
	Entry("masks from an option's name on", "gavel test --password=hunter2 ./slots", "gavel test --[masked]"),
	Entry("masks the login of a URL", "git push https://me:hunter2@git.example/acme/app", "git push https://[masked]@git.example/acme/app"),
)

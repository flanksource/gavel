package commit

import (
	"github.com/flanksource/clicky/process"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("git lock holders", func() {
	holder := func(pid int, access string) process.Holder {
		return process.Holder{Process: process.Process{PID: pid}, Descriptor: process.Descriptor{Access: access}}
	}
	hidden := func(pid int, name string) process.Process { return process.Process{PID: pid, Name: name} }

	DescribeTable("blocks removal for anyone who may be writing",
		func(found process.Search, expected lockHolders, stale bool) {
			holders := classifyLockHolders(found)
			Expect(holders).To(Equal(expected))
			Expect(gitLockDiagnosis{age: 2 * gitStaleLockAge, lockHolders: holders}.stale()).To(Equal(stale))
		},
		Entry("nobody", process.Search{}, lockHolders{}, true),
		Entry("read-only watchers", process.Search{Holders: []process.Holder{holder(4256, process.AccessRead), holder(34736, process.AccessRead)}},
			lockHolders{}, true),
		Entry("a writer", process.Search{Holders: []process.Holder{holder(101, process.AccessWrite)}}, lockHolders{writers: []string{"101"}}, false),
		Entry("a reader and writer", process.Search{Holders: []process.Holder{holder(102, process.AccessReadWrite)}},
			lockHolders{writers: []string{"102"}}, false),
		Entry("unknown access", process.Search{Holders: []process.Holder{holder(103, "")}}, lockHolders{writers: []string{"103"}}, false),
		Entry("one process with several descriptors, once",
			process.Search{Holders: []process.Holder{holder(106, process.AccessRead), holder(106, process.AccessWrite), holder(106, process.AccessReadWrite)}},
			lockHolders{writers: []string{"106"}}, false),
		Entry("a git process that cannot be inspected",
			process.Search{Unreadable: []process.Process{hidden(201, "git"), hidden(202, "git-remote-http"), hidden(1, "launchd")}},
			lockHolders{hiddenGits: []string{"201", "202"}, uninspected: 1}, false),
		Entry("other processes that cannot be inspected",
			process.Search{Unreadable: []process.Process{hidden(1, "launchd"), hidden(2, "gitea")}}, lockHolders{uninspected: 2}, true),
	)
})

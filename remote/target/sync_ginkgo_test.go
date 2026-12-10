package target

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SelectSyncer", func() {
	all := Capabilities{HasRsync: true, HasGit: true, HasTar: true}
	gitOnly := Capabilities{HasGit: true, HasTar: true}
	gitNoTar := Capabilities{HasGit: true}
	none := Capabilities{}
	transport := Transport{Target: "linux"}
	down := []string{".gavel/"}

	DescribeTable("picks a syncer the capabilities satisfy",
		func(mode string, local, remote Capabilities, isGitRepo bool, down []string, want string) {
			syncer, err := SelectSyncer(SyncRequest{Mode: mode, Local: local, Remote: remote, IsGitRepo: isGitRepo, Down: down, Transport: transport})
			Expect(err).NotTo(HaveOccurred())
			Expect(syncer.Name()).To(Equal(want))
		},
		Entry("auto: rsync on both ends", "auto", all, all, true, down, "rsync"),
		Entry("auto: rsync on both ends outside a git repo", "auto", all, all, false, down, "rsync"),
		Entry("auto: no rsync on the target, git repo", "auto", all, gitOnly, true, down, "git"),
		Entry("auto: no rsync on the host, git repo", "auto", gitOnly, all, true, down, "git"),
		Entry("auto: git without tar and nothing to bring back", "auto", all, gitNoTar, true, []string(nil), "git"),
		Entry("explicit git although rsync is available", "git", all, all, true, down, "git"),
		Entry("explicit rsync", "rsync", all, all, false, down, "rsync"),
	)

	DescribeTable("fails rather than falling back",
		func(mode string, local, remote Capabilities, isGitRepo bool, down []string, wantErr string) {
			_, err := SelectSyncer(SyncRequest{Mode: mode, Local: local, Remote: remote, IsGitRepo: isGitRepo, Down: down, Transport: transport})
			Expect(err).To(MatchError(wantErr))
		},
		Entry("auto: neither rsync nor git on the target", "auto", all, none, true, down,
			"remote target linux cannot sync: rsync is missing on the target and git sync needs git on the target; install rsync or git in the image or set sync.mode"),
		Entry("auto: no rsync on the target outside a git repo", "auto", all, gitOnly, false, down,
			"remote target linux cannot sync: rsync is missing on the target and git sync needs a workspace that is a git repository root; install rsync or git in the image or set sync.mode"),
		Entry("auto: git without tar but down paths to bring back", "auto", all, gitNoTar, true, down,
			"remote target linux: git sync copies sync.down [.gavel/] back with tar, which the target lacks; install tar or set sync.down to []"),
		Entry("explicit rsync without rsync on the target", "rsync", all, gitOnly, true, down,
			"remote target linux: sync.mode rsync needs rsync on the target"),
		Entry("explicit rsync without rsync on the host", "rsync", gitOnly, all, true, down,
			"remote target linux: sync.mode rsync needs rsync on the host"),
		Entry("explicit git without git on the target", "git", all, Capabilities{HasRsync: true, HasTar: true}, true, down,
			"remote target linux: git sync needs git on the target"),
		Entry("explicit git outside a git repo", "git", all, all, false, down,
			"remote target linux: git sync needs a workspace that is a git repository root"),
		Entry("unknown mode", "scp", all, all, true, down,
			`remote target linux: sync.mode "scp": want auto, git or rsync`),
	)
})

var _ = Describe("sync commands", func() {
	transport := Transport{Target: "linux", RSH: []string{"/opt/my tools/gavel", RSHCommand}, Root: "/workspace"}

	It("mirrors the workspace up with gitignore filtering and extra excludes", func() {
		Expect(rsyncUpArgs(transport, SyncUp{LocalRoot: "/repo/", RemoteRoot: "/workspace/src", Exclude: []string{"node_modules/"}})).To(Equal([]string{
			"-az", "--delete", "--filter=:- .gitignore", "--exclude=/.git", "--exclude=node_modules/",
			"-e", "'/opt/my tools/gavel' __target-rsh", "/repo/", "linux:/workspace/src/",
		}))
	})

	It("copies the expanded down paths back from a list on stdin, recursively and without --delete", func() {
		Expect(rsyncDownArgs(transport, SyncDown{RemoteRoot: "/workspace/src/", LocalRoot: "/repo"})).To(Equal([]string{
			"-az", "-r", "--files-from=-", "-e", "'/opt/my tools/gavel' __target-rsh", "linux:/workspace/src/", "/repo/",
		}))
	})

	It("tars the expanded down paths from a list on stdin", func() {
		Expect(tarDownArgv("/work space/src")).To(Equal([]string{"sh", "-c", "cd '/work space/src' && exec tar -cf - -T -"}))
	})

	It("pushes the snapshot over ext:: through the rsh", func() {
		Expect(gitPushArgs(transport, "/repo", "/workspace/repo.git", "abc123", "refs/gavel/offload/abc123")).To(Equal([]string{
			"-C", "/repo", "-c", "protocol.ext.allow=always", "push", "-q", "--force",
			"ext::/opt/my% tools/gavel __target-rsh linux %S /workspace/repo.git", "abc123:refs/gavel/offload/abc123",
		}))
	})

	It("checks the pushed ref out into the source dir and drops it", func() {
		Expect(gitCheckoutScript("/workspace/repo.git", "/workspace/src", "abc123", "refs/gavel/offload/abc123")).To(Equal(
			"set -e\n" +
				"if [ ! -d /workspace/src/.git ]; then mkdir -p /workspace/src && git -C /workspace/src init -q; fi\n" +
				"git -C /workspace/src fetch -q /workspace/repo.git refs/gavel/offload/abc123\n" +
				"git -C /workspace/src checkout -q --detach -f abc123\n" +
				"git -C /workspace/src clean -fdq\n" +
				"git -C /workspace/repo.git update-ref -d refs/gavel/offload/abc123"))
	})
})

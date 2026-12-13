package runner

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/verify"
)

var _ = Describe("SelectSyncer", func() {
	all := Capabilities{HasRsync: true, HasGit: true, HasTar: true}
	gitOnly := Capabilities{HasGit: true, HasTar: true}
	gitNoTar := Capabilities{HasGit: true}
	none := Capabilities{}
	transport := Transport{Runner: "linux"}
	down := []string{".gavel/"}

	DescribeTable("picks a syncer the capabilities satisfy",
		func(mode string, local, remote Capabilities, isGitRepo bool, down []string, want string) {
			syncer, err := SelectSyncer(SyncRequest{Mode: mode, Local: local, Remote: remote, IsGitRepo: isGitRepo, Down: down, Transport: transport})
			Expect(err).NotTo(HaveOccurred())
			Expect(syncer.Name()).To(Equal(want))
		},
		Entry("auto: rsync on both ends", "auto", all, all, true, down, "rsync"),
		Entry("auto: rsync on both ends outside a git repo", "auto", all, all, false, down, "rsync"),
		Entry("auto: no rsync on the runner, git repo", "auto", all, gitOnly, true, down, "git"),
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
		Entry("auto: neither rsync nor git on the runner", "auto", all, none, true, down,
			"remote runner linux cannot sync: rsync is missing on the runner and git sync needs git on the runner; install rsync or git in the image or set sync.mode"),
		Entry("auto: no rsync on the runner outside a git repo", "auto", all, gitOnly, false, down,
			"remote runner linux cannot sync: rsync is missing on the runner and git sync needs a workspace that is a git repository root; install rsync or git in the image or set sync.mode"),
		Entry("auto: git without tar but down paths to bring back", "auto", all, gitNoTar, true, down,
			"remote runner linux: git sync copies sync.down [.gavel/] back with tar, which the runner lacks; install tar or set sync.down to []"),
		Entry("explicit rsync without rsync on the runner", "rsync", all, gitOnly, true, down,
			"remote runner linux: sync.mode rsync needs rsync on the runner"),
		Entry("explicit rsync without rsync on the host", "rsync", gitOnly, all, true, down,
			"remote runner linux: sync.mode rsync needs rsync on the host"),
		Entry("explicit git without git on the runner", "git", all, Capabilities{HasRsync: true, HasTar: true}, true, down,
			"remote runner linux: git sync needs git on the runner"),
		Entry("explicit git outside a git repo", "git", all, all, false, down,
			"remote runner linux: git sync needs a workspace that is a git repository root"),
		Entry("unknown mode", "scp", all, all, true, down,
			`remote runner linux: sync.mode "scp": want auto, git or rsync`),
	)

	Describe("an ssh runner's gavel server", func() {
		server := Capabilities{HasGit: true, HasTar: true, GavelServer: true}
		builder := Transport{Runner: "builder"}
		ssh := &verify.SSHRunner{URL: "ssh://runner.example:2222"}

		It("syncs by git push, even with rsync on the host", func() {
			syncer, err := SelectSyncer(SyncRequest{Mode: "auto", Local: all, Remote: server, IsGitRepo: true, Down: down, Transport: builder, SSH: ssh})
			Expect(err).NotTo(HaveOccurred())
			Expect(syncer).To(Equal(sshSyncer{t: builder, cfg: *ssh}))
		})

		DescribeTable("fails rather than falling back",
			func(mode string, isGitRepo bool, wantErr string) {
				_, err := SelectSyncer(SyncRequest{Mode: mode, Local: all, Remote: server, IsGitRepo: isGitRepo, Down: down, Transport: builder, SSH: ssh})
				Expect(err).To(MatchError(wantErr))
			},
			Entry("explicit rsync", "rsync", true, `remote runner builder: sync.mode "rsync": ssh runners sync with git`),
			Entry("outside a git repo", "auto", false,
				"remote runner builder: ssh runners sync with git, which needs git on the host and a workspace that is a git repository root"),
		)

		It("moves nothing until bound to a workspace", func() {
			syncer, err := SelectSyncer(SyncRequest{Mode: "git", Local: all, Remote: server, IsGitRepo: true, Down: down, Transport: builder, SSH: ssh})
			Expect(err).NotTo(HaveOccurred())
			unbound := "remote runner builder: an ssh runner syncs into a workspace, and none was opened"
			Expect(syncer.Up(context.Background(), SyncUp{LocalRoot: "/work/app"})).To(MatchError(unbound))
			Expect(syncer.RemoveAll(context.Background(), "/srv/work/workspaces/acme/app/main/src/out")).To(MatchError(unbound))
		})
	})
})

var _ = Describe("sync commands", func() {
	transport := Transport{Runner: "linux", RSH: []string{"/opt/my tools/gavel", RSHCommand, "/my project"}, Root: "/workspace"}

	It("mirrors the workspace up with gitignore filtering and extra excludes", func() {
		Expect(rsyncUpArgs(transport, SyncUp{LocalRoot: "/repo/", RemoteRoot: "/workspace/src", Exclude: []string{"node_modules/"}})).To(Equal([]string{
			"-az", "--delete", "--filter=:- .gitignore", "--exclude=/.git", "--exclude=node_modules/",
			"-e", "'/opt/my tools/gavel' __remote-rsh '/my project'", "/repo/", "linux:/workspace/src/",
		}))
	})

	It("copies the expanded down paths back from a list on stdin, recursively and without --delete", func() {
		Expect(rsyncDownArgs(transport, SyncDown{RemoteRoot: "/workspace/src/", LocalRoot: "/repo"})).To(Equal([]string{
			"-az", "-r", "--files-from=-", "-e", "'/opt/my tools/gavel' __remote-rsh '/my project'", "linux:/workspace/src/", "/repo/",
		}))
	})

	It("tars the expanded down paths from a list on stdin", func() {
		Expect(tarDownArgv("/work space/src")).To(Equal([]string{"sh", "-c", "cd '/work space/src' && exec tar -cf - -T -"}))
	})

	It("pushes the snapshot over ext:: through the rsh", func() {
		Expect(gitPushArgs(transport, "/repo", "/workspace/repo.git", "abc123", "refs/gavel/offload/abc123")).To(Equal([]string{
			"-C", "/repo", "-c", "protocol.ext.allow=always", "push", "--progress", "--force",
			"ext::/opt/my% tools/gavel __remote-rsh /my% project linux %S /workspace/repo.git", "abc123:refs/gavel/offload/abc123",
		}))
	})

})

package serve

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ParseOSRelease", func() {
	It("reads ID, ID_LIKE and VERSION_CODENAME, quoted or not", func() {
		Expect(ParseOSRelease("NAME=\"Linux Mint\"\nID=linuxmint\nID_LIKE=\"ubuntu debian\"\nVERSION_CODENAME=wilma\n")).
			To(Equal(OSRelease{ID: "linuxmint", IDLike: "ubuntu debian", Codename: "wilma"}))
	})
})

var _ = DescribeTable("PlanGitUpgrade",
	func(release OSRelease, wantSource string, wantInstall []string) {
		plan, err := PlanGitUpgrade(release)
		Expect(err).NotTo(HaveOccurred())
		Expect(plan.Source).To(Equal(wantSource))
		Expect(plan.Commands[len(plan.Commands)-1]).To(Equal(wantInstall))
	},
	Entry("Ubuntu takes the git-core PPA", OSRelease{ID: "ubuntu", IDLike: "debian", Codename: "jammy"},
		"ppa:git-core/ppa", []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "git"}),
	Entry("an Ubuntu derivative takes the PPA too", OSRelease{ID: "linuxmint", IDLike: "ubuntu debian"},
		"ppa:git-core/ppa", []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "git"}),
	Entry("Debian takes its codename's backports", OSRelease{ID: "debian", Codename: "bookworm"},
		"bookworm-backports", []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "-t", "bookworm-backports", "git"}),
)

var _ = Describe("PlanGitUpgrade outside the Debian family or without a codename", func() {
	It("plans nothing for Fedora", func() {
		Expect(PlanGitUpgrade(OSRelease{ID: "fedora"})).To(BeNil())
	})

	It("fails for Debian without VERSION_CODENAME", func() {
		_, err := PlanGitUpgrade(OSRelease{ID: "debian"})
		Expect(err).To(MatchError(ContainSubstring("no VERSION_CODENAME")))
	})
})

var _ = DescribeTable("GitTooOld",
	func(output, want string) {
		Expect(GitTooOld(output)).To(Equal(want))
	},
	Entry("Ubuntu 22.04's git", "git version 2.34.1", "git 2.34 is older than 2.42, which blame --contents with a revision needs"),
	Entry("the recommended release", "git version 2.42.0", ""),
	Entry("no git", "", "git is not installed"),
)

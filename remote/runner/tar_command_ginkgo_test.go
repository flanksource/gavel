package runner

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("TarCommand", func() {
	var src, dst string

	BeforeEach(func() {
		src, dst = GinkgoT().TempDir(), GinkgoT().TempDir()
	})

	write := func(root, rel, content string, mode os.FileMode) {
		path := filepath.Join(root, rel)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), mode)).To(Succeed())
	}

	It("round-trips what the patterns match through create and extract", func() {
		write(src, ".gavel/report.json", "{}", 0o644)
		write(src, ".gavel/bin/tool", "#!/bin/sh\n", 0o755)
		write(src, "coverage.out", "mode: set\n", 0o644)
		write(src, "main.go", "package main\n", 0o644)
		Expect(os.Symlink("report.json", filepath.Join(src, ".gavel", "latest"))).To(Succeed())

		var stream bytes.Buffer
		Expect(RunTarCommand([]string{"create", src, ".gavel/", "*.out"}, nil, &stream)).To(Succeed())
		Expect(RunTarCommand([]string{"extract", dst}, &stream, nil)).To(Succeed())

		Expect(os.ReadFile(filepath.Join(dst, ".gavel", "report.json"))).To(Equal([]byte("{}")))
		Expect(os.ReadFile(filepath.Join(dst, "coverage.out"))).To(Equal([]byte("mode: set\n")))
		Expect(os.Readlink(filepath.Join(dst, ".gavel", "latest"))).To(Equal("report.json"))
		info, err := os.Stat(filepath.Join(dst, ".gavel", "bin", "tool"))
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o755)))
		Expect(filepath.Join(dst, "main.go")).NotTo(BeAnExistingFile(), "only matched paths travel")
	})

	It("writes one file with its mode, replacing what was there", func() {
		write(dst, "src/.gavel/creds/token", "old", 0o644)
		Expect(RunTarCommand([]string{"extract", dst, "--file", "src/.gavel/creds/token", "--mode", "0600"}, strings.NewReader("new"), nil)).To(Succeed())

		Expect(os.ReadFile(filepath.Join(dst, "src", ".gavel", "creds", "token"))).To(Equal([]byte("new")))
		info, err := os.Stat(filepath.Join(dst, "src", ".gavel", "creds", "token"))
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))
	})

	It("preserves private directory modes during a round trip", func() {
		Expect(os.Mkdir(filepath.Join(src, "private"), 0o700)).To(Succeed())
		write(src, "private/input.xml", "<input/>", 0o600)
		var stream bytes.Buffer
		Expect(RunTarCommand([]string{"create", src, "private"}, nil, &stream)).To(Succeed())
		Expect(RunTarCommand([]string{"extract", dst}, &stream, nil)).To(Succeed())
		info, err := os.Stat(filepath.Join(dst, "private"))
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o700)))
	})

	It("preserves the previous file if a transfer stops mid-file", func() {
		write(dst, "result.xml", "<previous/>", 0o600)
		var stream bytes.Buffer
		archive := tar.NewWriter(&stream)
		Expect(archive.WriteHeader(&tar.Header{Name: "result.xml", Mode: 0o600, Size: 16})).To(Succeed())
		Expect(archive.Write([]byte("<partial"))).To(Equal(len("<partial")))
		Expect(RunTarCommand([]string{"extract", dst}, &stream, nil)).To(MatchError(ContainSubstring("unexpected EOF")))
		Expect(os.ReadFile(filepath.Join(dst, "result.xml"))).To(Equal([]byte("<previous/>")))
	})

	It("removes a path inside dir, and a missing one is no error", func() {
		write(dst, "src/.gavel/creds/token", "x", 0o600)
		Expect(RunTarCommand([]string{"remove", dst, "src/.gavel/creds"}, nil, nil)).To(Succeed())
		Expect(filepath.Join(dst, "src", ".gavel", "creds")).NotTo(BeAnExistingFile())
		Expect(RunTarCommand([]string{"remove", dst, "src/.gavel/creds"}, nil, nil)).To(Succeed())
	})

	DescribeTable("refuses a path leaving dir", func(args []string, wantErr string) {
		Expect(RunTarCommand(append([]string{args[0], dst}, args[1:]...), strings.NewReader("x"), nil)).To(MatchError(ContainSubstring(wantErr)))
	},
		Entry("extract --file", []string{"extract", "--file", "../escape", "--mode", "0644"}, `tar entry "../escape" leaves the workspace`),
		Entry("remove", []string{"remove", "../escape"}, `tar entry "../escape" leaves the workspace`),
		Entry("remove dir itself", []string{"remove", "."}, "refuse to remove"),
		Entry("a bad mode", []string{"extract", "--file", "a", "--mode", "rwx"}, `--mode "rwx"`),
		Entry("an unknown verb", []string{"list"}, "usage: gavel __tar"),
	)

	DescribeTable("refuses to follow a symlink out of dir, leaving the outside untouched", func(args []string) {
		outside := GinkgoT().TempDir()
		write(outside, "x", "outside", 0o644)
		Expect(os.Symlink(outside, filepath.Join(dst, "link"))).To(Succeed())

		Expect(RunTarCommand(append([]string{args[0], dst}, args[1:]...), strings.NewReader("inside"), nil)).To(MatchError(ContainSubstring("escapes")))

		Expect(os.ReadFile(filepath.Join(outside, "x"))).To(Equal([]byte("outside")))
	},
		Entry("extract --file", []string{"extract", "--file", "link/x", "--mode", "0644"}),
		Entry("remove", []string{"remove", "link/x"}),
	)
})

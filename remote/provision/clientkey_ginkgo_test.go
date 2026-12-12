package provision

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
)

// fakePrompter answers every yes/no question with answer and each Ask with
// the next of replies, recording each question.
type fakePrompter struct {
	answer    bool
	replies   []string
	questions []string
}

func (f *fakePrompter) Confirm(question string) (bool, error) {
	f.questions = append(f.questions, question)
	return f.answer, nil
}

func (f *fakePrompter) Ask(question string) (string, error) {
	f.questions = append(f.questions, question)
	Expect(f.replies).NotTo(BeEmpty(), "unexpected question %q", question)
	reply := f.replies[0]
	f.replies = f.replies[1:]
	return reply, nil
}

// noKeyFixture has no ~/.ssh/id_ed25519.pub and an ssh-agent holding only a 2048-bit RSA key.
func noKeyFixture() *provisionFixture {
	f := newProvisionFixture(linuxSudoProbe)
	Expect(os.Remove(filepath.Join(f.home, ".ssh", "id_ed25519.pub"))).To(Succeed())
	f.runner.replies["-L"] = rsaKeyLine(2048, "old@laptop") + "\n"
	return f
}

func (f *provisionFixture) defaultKey() string { return filepath.Join(f.home, ".ssh", "id_ed25519") }

// fakeKeygen makes ssh-keygen write an ed25519 key at its -f path, encrypted
// when passphrase is set, and returns the public key line it writes.
func (f *provisionFixture) fakeKeygen(passphrase string) string {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	key, err := ssh.NewPublicKey(public)
	Expect(err).NotTo(HaveOccurred())
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))) + " gavel@laptop"
	block, err := ssh.MarshalPrivateKey(private, "gavel@laptop")
	if passphrase != "" {
		block, err = ssh.MarshalPrivateKeyWithPassphrase(private, "gavel@laptop", []byte(passphrase))
	}
	Expect(err).NotTo(HaveOccurred())
	build := f.runner.onRun
	f.runner.onRun = func(name string, args []string) {
		build(name, args)
		if name == "ssh-keygen" {
			path := args[slices.Index(args, "-f")+1]
			Expect(os.WriteFile(path, pem.EncodeToMemory(block), 0o600)).To(Succeed())
			Expect(os.WriteFile(path+".pub", []byte(line+"\n"), 0o644)).To(Succeed())
		}
	}
	return line
}

func keygenCall(path string, extra ...string) []string {
	host, err := os.Hostname()
	Expect(err).NotTo(HaveOccurred())
	return append([]string{"ssh-keygen", "-t", "ed25519", "-f", path, "-C", "gavel@" + host}, extra...)
}

var _ = Describe("Add without a client key the runner accepts", func() {
	It("offers to create one before any ssh call, loads its passphrase into ssh-agent and authorizes it", func() {
		f := noKeyFixture()
		prompter := &fakePrompter{answer: true}
		f.p.Prompter = prompter
		pub := f.fakeKeygen("correct horse")

		_, err := f.p.Add(ctx(), addOpts(false))
		Expect(err).NotTo(HaveOccurred())

		created := []string{f.defaultKey()}
		Expect(prompter.questions).To(Equal([]string{"No SSH key the runner accepts. Create ~/.ssh/id_ed25519 with ssh-keygen -t ed25519? [Y/n]"}))
		Expect(f.stderr.String()).To(ContainSubstring("ssh-rsa keys must be at least 3072 bits"))
		Expect(f.runner.calls[:4]).To(Equal([][]string{
			{"ssh-add", "-L"}, keygenCall(created[0]), remote.AgentLoadCommand(created[0]), {"ssh", "-G", "me@builder.lan"},
		}))
		Expect(f.runner.interactive).To(Equal([][]string{keygenCall(created[0]), remote.AgentLoadCommand(created[0])}))
		authorize := slices.IndexFunc(f.runner.calls, func(call []string) bool { return strings.Contains(call[len(call)-1], "ssh authorize") })
		Expect(f.runner.stdins[authorize]).To(Equal(pub + "\n"))
		Expect(f.store.upserted["builder"].SSH.Identity).To(Equal(created[0]))
	})

	DescribeTable("returns ErrNoClientKey without creating a key",
		func(prompter *fakePrompter, dryRun bool, wantText string, wantQuestions int) {
			f := noKeyFixture()
			if prompter != nil {
				f.p.Prompter = prompter
			}
			opts := addOpts(false)
			opts.DryRun = dryRun
			_, err := f.p.Add(ctx(), opts)
			Expect(err).To(MatchError(ErrNoClientKey))
			Expect(err.Error()).To(ContainSubstring(wantText))
			Expect(f.runner.calls).To(Equal([][]string{{"ssh-add", "-L"}}))
			if prompter != nil {
				Expect(prompter.questions).To(HaveLen(wantQuestions))
			}
		},
		Entry("when the user declines", &fakePrompter{answer: false}, false, "ssh-keygen -t ed25519", 1),
		Entry("without a terminal, naming --create-key", nil, false, "or rerun with --create-key", 0),
		Entry("in a dry run, never asking", &fakePrompter{answer: true}, true, "ssh-keygen -t ed25519", 0),
	)

	It("creates the key without a passphrase or prompt with --create-key, and warns to add one", func() {
		f := noKeyFixture()
		prompter := &fakePrompter{answer: false}
		f.p.Prompter = prompter
		pub := f.fakeKeygen("")
		opts := addOpts(false)
		opts.CreateKey = true

		_, err := f.p.Add(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())

		Expect(f.runner.calls[1]).To(Equal(keygenCall(f.defaultKey(), "-N", "")))
		Expect(f.runner.interactive).To(BeEmpty())
		Expect(prompter.questions).To(BeEmpty())
		Expect(f.stderr.String()).To(ContainSubstring("without a passphrase"))
		Expect(f.stderr.String()).To(ContainSubstring("ssh-keygen -p -f " + f.defaultKey()))
		Expect(f.stderr.String()).To(ContainSubstring(strings.Join(remote.AgentLoadCommand(f.defaultKey()), " ")))
		Expect(f.store.upserted["builder"].SSH.Identity).To(Equal(f.defaultKey()))
		Expect(f.runner.stdins).To(ContainElement(pub + "\n"))
	})

	It("plans the key a dry run with --create-key would create, without running ssh-keygen", func() {
		f := noKeyFixture()
		opts := addOpts(false)
		opts.DryRun, opts.CreateKey = true, true

		result, err := f.p.Add(ctx(), opts)
		Expect(err).NotTo(HaveOccurred())

		Expect(slices.ContainsFunc(f.runner.calls, func(call []string) bool { return call[0] == "ssh-keygen" })).To(BeFalse())
		Expect(f.defaultKey()).NotTo(BeAnExistingFile())
		Expect(result.Steps[2].Reason).To(HavePrefix("would create ~/.ssh/id_ed25519"))
		Expect(result.Runner.SSH.Identity).To(Equal(f.defaultKey()))
	})

	It("never overwrites an existing ~/.ssh/id_ed25519 the runner cannot use", func() {
		f := noKeyFixture()
		Expect(os.WriteFile(f.defaultKey(), []byte("existing"), 0o600)).To(Succeed())
		opts := addOpts(false)
		opts.CreateKey = true

		_, err := f.p.Add(ctx(), opts)
		Expect(err).To(MatchError(ContainSubstring(f.defaultKey() + " exists")))
		Expect(os.ReadFile(f.defaultKey())).To(Equal([]byte("existing")))
		Expect(f.runner.calls).To(Equal([][]string{{"ssh-add", "-L"}}))
	})
})

var _ = DescribeTable("TerminalPrompter.Confirm",
	func(answer string, want bool, wantErr string) {
		var out strings.Builder
		got, err := TerminalPrompter{In: strings.NewReader(answer), Out: &out}.Confirm("Create? [Y/n]")
		Expect(out.String()).To(Equal("Create? [Y/n] "))
		if wantErr != "" {
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(want))
	},
	Entry("enter accepts the default yes", "\n", true, ""),
	Entry("y", "y\n", true, ""),
	Entry("NO", "NO\n", false, ""),
	Entry("anything else is an error", "maybe\n", false, `answer "maybe": want y or n`),
	Entry("a closed terminal is an error", "", false, "read answer"),
)

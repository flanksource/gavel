package serve

import (
	"os/user"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type chownCall struct {
	path     string
	uid, gid int
}

// fakeOwnership is a service user that exists once created, recording useradd and chown calls.
type fakeOwnership struct {
	exists  bool
	added   [][2]string
	chowned []chownCall
}

func (f *fakeOwnership) ownership() ownership {
	return ownership{
		lookup: func(name string) (*user.User, error) {
			if !f.exists {
				return nil, user.UnknownUserError(name)
			}
			return &user.User{Username: name, Uid: "990", Gid: "991"}, nil
		},
		addUser: func(name, home string) error {
			f.added, f.exists = append(f.added, [2]string{name, home}), true
			return nil
		},
		chown: func(path string, uid, gid int) error {
			f.chowned = append(f.chowned, chownCall{path, uid, gid})
			return nil
		},
	}
}

var _ = Describe("RunnerData read-only checks", func() {
	It("reports a missing key and host key without creating the data dir, then sees them once written", func() {
		dir := filepath.Join(GinkgoT().TempDir(), "gavel")
		own := &fakeOwnership{}
		data := RunnerData{Dir: dir, Owner: "gavel", own: own.ownership()}
		key := newPublicKey()

		path, authorized, err := data.KeyAuthorized(key)
		Expect(err).NotTo(HaveOccurred())
		line, err := data.ExistingHostPublicKey()
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{path, authorized, line, own.added, own.chowned}).To(Equal([]any{filepath.Join(dir, AuthorizedKeysFile), false, "", [][2]string(nil), []chownCall(nil)}))
		Expect(dir).NotTo(BeADirectory())

		_, _, err = data.AuthorizeKey(key, "me@laptop", time.Now())
		Expect(err).NotTo(HaveOccurred())
		generated, err := data.HostPublicKey()
		Expect(err).NotTo(HaveOccurred())
		_, authorized, err = data.KeyAuthorized(key)
		Expect(err).NotTo(HaveOccurred())
		line, err = data.ExistingHostPublicKey()
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{authorized, line}).To(Equal([]any{true, generated}))
	})
})

var _ = Describe("RunnerData for a --system runner", func() {
	It("creates the missing service user, then hands authorized_keys and the data dir to it", func() {
		dir := filepath.Join(GinkgoT().TempDir(), "gavel")
		own := &fakeOwnership{}
		data := RunnerData{Dir: dir, Owner: "gavel", own: own.ownership()}

		path, added, err := data.AuthorizeKey(newPublicKey(), "me@laptop", time.Now())
		Expect(err).NotTo(HaveOccurred())

		Expect(added).To(BeTrue())
		Expect(path).To(Equal(filepath.Join(dir, AuthorizedKeysFile)))
		Expect(own.added).To(Equal([][2]string{{"gavel", dir}}))
		Expect(own.chowned).To(Equal([]chownCall{{dir, 990, 991}, {path, 990, 991}}))
	})

	It("hands the host key to an existing service user without creating one", func() {
		dir := filepath.Join(GinkgoT().TempDir(), "gavel")
		own := &fakeOwnership{exists: true}
		data := RunnerData{Dir: dir, Owner: "gavel", own: own.ownership()}

		line, err := data.HostPublicKey()
		Expect(err).NotTo(HaveOccurred())

		Expect(strings.Fields(line)).To(HaveLen(2))
		Expect(own.added).To(BeEmpty())
		Expect(own.chowned).To(Equal([]chownCall{{dir, 990, 991}, {filepath.Join(dir, HostKeyFile), 990, 991}}))
	})
})

package github

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type rotatingInstallation struct {
	token string
	err   error
}

func (i *rotatingInstallation) InstallationTokenSource(int64) func() (string, error) {
	return func() (string, error) { return i.token, i.err }
}

var _ = Describe("GitHub installation collection scope", func() {
	It("retains authorized data through rotation and separates accounts, installations and origins", func() {
		source := &rotatingInstallation{token: "first"}
		opts := Options{}.ForInstallation(source, 123)
		Expect(opts.InstallationID()).To(Equal(int64(123)))
		token, err := opts.token()
		Expect(err).NotTo(HaveOccurred())
		scope := opts.readScope(token)
		source.token = "second"
		token, err = opts.token()
		Expect(err).NotTo(HaveOccurred())
		Expect(opts.readScope(token)).To(Equal(scope))
		Expect(Options{}.ForInstallation(source, 124).readScope(token)).NotTo(Equal(scope))
		Expect(Options{}.readScope(token)).NotTo(Equal(scope))
		GinkgoT().Setenv("GITHUB_API_URL", "https://api.example.invalid")
		Expect(opts.readScope(token)).NotTo(Equal(scope))
		source.err = errors.New("revoked installation")
		_, err = FetchJob(opts, 1, 2)
		Expect(err).To(MatchError(source.err))
	})
})

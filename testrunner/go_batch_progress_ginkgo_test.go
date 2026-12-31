package testrunner

import (
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = It("shows the packages of a go test batch as they start and end, before the batch does", func() {
	dir := GinkgoT().TempDir()
	Expect(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n"), 0o600)).To(Succeed())
	updates := make(chan []parsers.Test, 16)
	o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: dir}, streamer: NewSharedTestStreamer(updates)}
	pending := func(path string, framework parsers.Framework) parsers.Test {
		return parsers.Test{Name: path, PackagePath: path, WorkDir: dir, Framework: framework, Pending: true}
	}
	o.streamer.SetPackageOutline([]parsers.Test{pending("./git", parsers.GoTest), pending(".", parsers.Ginkgo), pending("./todo", parsers.GoTest)})
	progress, err := o.newGoBatchProgress(goBatchPlan{packages: []string{"./git", ".", "./todo"}, ginkgo: []string{"."}})
	Expect(err).NotTo(HaveOccurred())
	for _, chunk := range []string{
		`{"Action":"start","Package":"example.com/app/git"}` + "\n" + `{"Action":"start","Pack`,
		`age":"example.com/app"}` + "\n" + `{"Action":"pass","Package":"example.com/app/git","Test":"TestA"}` + "\n",
		`{"Action":"fail","Package":"example.com/app/git","Elapsed":1.5}` + "\n" + `{"Action":"start","Package":"example.com/app/untested"}` + "\n",
	} {
		Expect(progress.Write([]byte(chunk))).To(Equal(len(chunk)))
	}
	var last []parsers.Test
	for len(updates) > 0 {
		last = <-updates
	}
	git, app := pending("./git", parsers.GoTest), pending(".", parsers.Ginkgo)
	git.Pending, git.Failed, git.Duration = false, true, 1500*time.Millisecond
	app.Pending, app.Running = false, true
	Expect(last).To(Equal([]parsers.Test{git, app, pending("./todo", parsers.GoTest)}))
})

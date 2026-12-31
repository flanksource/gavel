package entity

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/pr/blame"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/projects"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// stubPRs is a GitLab-kind provider double: its PRs, and every mutation the entity sent it.
type stubPRs struct {
	mu      sync.Mutex
	prs     map[int]*model.PRInfo
	runs    map[int]map[int64]*model.WorkflowRun
	threads map[int][]string
	calls   []string
	merges  []model.MergeInput
}

func (s *stubPRs) record(call string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
}

func (s *stubPRs) recorded() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

func (s *stubPRs) deps() Deps {
	return Deps{Resolve: func(provider.Options) (provider.Client, error) { return stubClient{s}, nil }}
}

type stubClient struct{ s *stubPRs }

func (c stubClient) Kind() string                                  { return "gitlab" }
func (c stubClient) Preflight(context.Context) error               { return nil }
func (c stubClient) DefaultBranch(context.Context) (string, error) { return "main", nil }
func (c stubClient) CreatePR(context.Context, model.CreatePRInput) (*model.CreatePRResult, error) {
	return nil, fmt.Errorf("not stubbed")
}
func (c stubClient) RecommendReviewers(blame.Request) (*blame.Recommendations, error) {
	return nil, fmt.Errorf("not stubbed")
}

func (c stubClient) OpenPRs(context.Context) ([]model.PRInfo, error) {
	var open []model.PRInfo
	for number := 1; number <= len(c.s.prs); number++ {
		if pr := c.s.prs[number]; pr != nil && pr.State == "OPEN" {
			open = append(open, *pr)
		}
	}
	return open, nil
}

func (c stubClient) Status(_ context.Context, number int, _ model.StatusOptions) (*model.StatusSnapshot, error) {
	pr, ok := c.s.prs[number]
	if !ok {
		return nil, fmt.Errorf("no PR #%d", number)
	}
	copied := *pr
	return &model.StatusSnapshot{PR: &copied, Runs: c.s.runs[number]}, nil
}

func (c stubClient) ResolveThread(_ context.Context, number int, thread string) error {
	for _, known := range c.s.threads[number] {
		if known == thread {
			c.s.record(fmt.Sprintf("resolve #%d %s", number, thread))
			return nil
		}
	}
	return fmt.Errorf("review thread %s does not belong to PR #%d", thread, number)
}

func (c stubClient) MergePR(_ context.Context, number int, input model.MergeInput) error {
	c.s.mu.Lock()
	c.s.merges = append(c.s.merges, input)
	c.s.mu.Unlock()
	c.s.record(fmt.Sprintf("merge #%d", number))
	return nil
}

func (c stubClient) ClosePR(_ context.Context, number int, comment string) error {
	c.s.record(fmt.Sprintf("close #%d %q", number, comment))
	return nil
}

func (c stubClient) ReopenPR(_ context.Context, number int, comment string) error {
	c.s.record(fmt.Sprintf("reopen #%d %q", number, comment))
	return nil
}

func (c stubClient) ApprovePR(_ context.Context, number int, body string) error {
	c.s.record(fmt.Sprintf("approve #%d %q", number, body))
	return nil
}

func (c stubClient) SetDraft(_ context.Context, number int, draft bool) error {
	c.s.record(fmt.Sprintf("set-draft #%d %t", number, draft))
	return nil
}

func (c stubClient) DisableAutoMerge(_ context.Context, number int) error {
	c.s.record(fmt.Sprintf("disable-auto-merge #%d", number))
	return nil
}

// refusedRun is the workflow run the stub refuses to rerun.
const refusedRun = 500

func (c stubClient) RerunJobs(_ context.Context, in model.RerunInput) error {
	if in.RunID == refusedRun {
		return fmt.Errorf("run %d refused", in.RunID)
	}
	c.s.record(fmt.Sprintf("rerun %+v", in))
	return nil
}

func (c stubClient) UpdateBranch(_ context.Context, number int, head string) error {
	c.s.record(fmt.Sprintf("update-branch #%d %s", number, head))
	return nil
}

// checkouts is a registered project with its main checkout on feature-a and a worktree on feature-b.
type checkouts struct {
	main, worktree, unregistered string
}

func newCheckouts() checkouts {
	root, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	c := checkouts{main: filepath.Join(root, "acme"), worktree: filepath.Join(root, "acme-b"), unregistered: filepath.Join(root, "other")}
	for _, dir := range []string{c.main, c.unregistered} {
		Expect(os.Mkdir(dir, 0o755)).To(Succeed())
		git(dir, "init", "-q", "-b", "main")
		git(dir, "-c", "user.email=dev@example.com", "-c", "user.name=dev", "commit", "-q", "--allow-empty", "-m", "seed")
	}
	git(c.main, "checkout", "-q", "-b", "feature-a")
	git(c.main, "worktree", "add", "-q", "-b", "feature-b", c.worktree)

	catalog := filepath.Join(root, "projects.json")
	DeferCleanup(projects.UseFileForTest(catalog))
	_, err = projects.NewFile(catalog).Create(context.Background(), projects.Project{Name: "acme", Dir: c.main})
	Expect(err).NotTo(HaveOccurred())
	return c
}

func git(dir string, args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %s: %s", strings.Join(args, " "), out)
	return strings.TrimSpace(string(out))
}

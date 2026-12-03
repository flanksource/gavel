package workspaceaccess

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type Root struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Source    string `json:"source"`
	Available bool   `json:"available" gorm:"-"`
}
type Repository interface {
	List(context.Context) ([]Root, error)
	Grant(context.Context, string) (Root, error)
	Revoke(context.Context, string) error
}
type Service struct {
	Pinned     []string
	Repository Repository
}
type Snapshot struct {
	Roots     []Root `json:"roots"`
	CanManage bool   `json:"canManage"`
}
type PreviewRequest struct {
	Path string `json:"path"`
}
type GrantRequest struct {
	Path          string `json:"path"`
	CanonicalPath string `json:"canonicalPath"`
}
type Denied struct {
	Root         string `json:"root"`
	ErrorMessage string `json:"error"`
	Code         string `json:"code"`
}

func (e *Denied) Error() string { return e.ErrorMessage }
func New(pinned []string) *Service {
	return &Service{Pinned: append([]string{}, pinned...), Repository: durable{}}
}
func Canonical(path string) (string, error) {
	resolved, err := resolve(path)
	if err != nil {
		return "", err
	}
	return resolved, requireDir(resolved)
}

// volumeNamePattern is no volume (a Unix path), a drive letter, or a UNC share.
var volumeNamePattern = regexp.MustCompile(`^(?:[A-Za-z]:|\\\\[^\\/]+\\[^\\/]+)?$`)

// resolve is path with every symlink followed, without checking what it names.
func resolve(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("folder path must be absolute")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	resolved = filepath.Clean(resolved)
	volume := filepath.VolumeName(resolved)
	if !volumeNamePattern.MatchString(volume) {
		return "", fmt.Errorf("folder path %q has an unrecognized volume", path)
	}
	rebuilt, ok := within(string(filepath.Separator), resolved[len(volume):])
	if !ok {
		return "", fmt.Errorf("folder path %q is not an absolute path", path)
	}
	return volume + rebuilt, nil
}

func requireDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("select a directory")
	}
	return nil
}

// within is path, a resolved path, rebuilt under root when it is root or lies
// below it; false when it lies elsewhere.
func within(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return "", false
	}
	if rel == "." {
		return root, true
	}
	if !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.Join(root, rel), true
}
func (s *Service) Roots(ctx context.Context) ([]Root, error) {
	roots, err := s.Repository.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, path := range s.Pinned {
		roots = append(roots, Root{Path: path, Source: "command-line"})
	}
	for i := range roots {
		_, err := Canonical(roots[i].Path)
		roots[i].Available = err == nil
	}
	return roots, nil
}

// Authorize is path's canonical directory when an enabled root holds it. Only
// a path a root holds is inspected, so a denied request never learns what the
// path names.
func (s *Service) Authorize(ctx context.Context, path string) (string, error) {
	resolved, err := resolve(path)
	if err != nil {
		return "", err
	}
	roots, err := s.enabledRoots(ctx)
	if err != nil {
		return "", err
	}
	for _, root := range roots {
		if authorized, ok := within(root, resolved); ok {
			return authorized, requireDir(authorized)
		}
	}
	return "", &Denied{Root: path, Code: "workspace_access_denied", ErrorMessage: fmt.Sprintf("Workspace access is not enabled for %s", path)}
}

// enabledRoots are the canonical pinned roots followed by the granted ones.
func (s *Service) enabledRoots(ctx context.Context) ([]string, error) {
	roots := make([]string, 0, len(s.Pinned))
	for _, pinned := range s.Pinned {
		canonical, err := Canonical(pinned)
		if err != nil {
			return nil, err
		}
		roots = append(roots, canonical)
	}
	granted, err := s.Repository.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, root := range granted {
		roots = append(roots, root.Path)
	}
	return roots, nil
}
func (s *Service) Grant(ctx context.Context, path, expected string) (Root, error) {
	canonical, err := Canonical(path)
	if err != nil {
		return Root{}, err
	}
	if canonical != expected {
		return Root{}, errors.New("folder changed since preview; review access again")
	}
	for _, pinned := range s.Pinned {
		root, err := Canonical(pinned)
		if err != nil {
			return Root{}, err
		}
		if _, ok := within(root, canonical); ok {
			return Root{}, errors.New("folder is already enabled by the command line")
		}
	}
	return s.Repository.Grant(ctx, canonical)
}

type grant struct {
	ID        string `gorm:"primaryKey"`
	MachineID string
	UserID    string
	Path      string
	CreatedAt time.Time
}

func (grant) TableName() string { return "workspace_access_grants" }

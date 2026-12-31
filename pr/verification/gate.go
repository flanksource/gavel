// Package verification is what a pull request must pass before gavel turns on
// its auto-merge: the fixtures of the project's pr.verification and, for a
// project that sets it, those the linked todos, the PR's description and the
// issues it closes declare.
package verification

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/gavel/fixtures/verifier"
	"github.com/flanksource/gavel/verify"
)

// Document is one fixture to run. A Remote one is text from the PR's provider,
// which anyone who can edit the PR or issue wrote.
type Document struct {
	Source, Body, Path string
	Remote             bool
}

var fixtureKind = regexp.MustCompile(`(?m)^kind:[ \t]*["']?Fixture["']?[ \t]*(?:#.*)?\r?$`)

func configured(dir string) ([]Document, error) {
	cfg, err := verify.LoadGavelConfig(dir)
	if err != nil {
		return nil, err
	}
	var docs []Document
	for i, entry := range cfg.PR.Verification {
		source := fmt.Sprintf(".gavel.yaml pr.verification[%d]", i)
		if (entry.Ref == "") == (entry.Inline == "") {
			return nil, fmt.Errorf("%s: specify exactly one of ref or inline", source)
		}
		doc := Document{Source: source, Body: entry.Inline}
		if entry.Ref != "" {
			root, err := os.OpenRoot(dir)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", source, err)
			}
			body, err := root.ReadFile(entry.Ref)
			closeErr := root.Close()
			if err != nil || closeErr != nil {
				return nil, fmt.Errorf("%s: %w", source, errors.Join(err, closeErr))
			}
			doc = Document{Source: source + " " + entry.Ref, Body: string(body), Path: filepath.Join(dir, entry.Ref)}
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func execute(ctx context.Context, dir string, docs []Document) error {
	trusted := strings.FieldsFunc(os.Getenv("GAVEL_TRUSTED_FIXTURES"), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
	var rejected []string
	for _, doc := range docs {
		if !doc.Remote {
			continue
		}
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(doc.Body)))
		if !slices.Contains(trusted, hash) {
			rejected = append(rejected, fmt.Sprintf("%s SHA256 %s", doc.Source, hash))
		}
	}
	if len(rejected) > 0 {
		return fmt.Errorf("review remote fixtures before adding their SHA256 to GAVEL_TRUSTED_FIXTURES: %s", strings.Join(rejected, ", "))
	}
	seen := map[[32]byte]bool{}
	for _, doc := range docs {
		key := sha256.Sum256([]byte(doc.Path + "\x00" + doc.Body))
		if seen[key] {
			continue
		}
		seen[key] = true
		if err := doc.verify(ctx, dir); err != nil {
			return fmt.Errorf("auto-merge verification %s: %w", doc.Source, err)
		}
	}
	return nil
}

func (doc Document) verify(ctx context.Context, dir string) error {
	if strings.TrimSpace(doc.Body) == "" {
		return fmt.Errorf("empty verification fixture")
	}
	if doc.Path == "" && fixtureKind.MatchString(doc.Body) {
		doc.Path = filepath.Join(dir, "verification.fixture.yaml")
	}
	v, err := verifier.NewVerifier(doc.Body, verifier.Source(doc.Path))
	if err != nil {
		return err
	}
	verdict, err := v.Verify(ctx, dir, nil)
	if err != nil {
		return err
	}
	if !verdict.OK {
		return fmt.Errorf("fixture did not pass: %s %s", verdict.Reason, verdict.Feedback)
	}
	return nil
}

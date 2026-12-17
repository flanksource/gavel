// Package comment prepares Markdown image attachments before publishing a PR comment.
package comment

import (
	"context"
	"crypto/sha256"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

type Image struct {
	Name, MediaType string
	Data            []byte
}

type Target struct {
	Upload func(context.Context, Image) (string, error)
	Post   func(context.Context, string) (string, error)
}

type reference struct {
	start, end int
	name       string
	destination
}

type Document struct {
	body   string
	images map[string]Image
	refs   []reference
}

func (d Document) ImageCount() int { return len(d.images) }

func Prepare(body, dir string) (Document, error) {
	if strings.TrimSpace(body) == "" {
		return Document{}, fmt.Errorf("empty PR comment")
	}
	src := []byte(body)
	root := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(src))
	// Goldmark retains the destination slice in the source, including for reference
	// definitions. Index those spans so code samples, titles and other links stay intact.
	positions := destinations{}
	links := map[*byte]bool{}
	var references []*ast.Image
	err := ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Link:
			if node.Reference != nil && len(node.Destination) > 0 {
				links[&node.Destination[0]] = true
			}
		case *ast.Image:
			if node.Reference != nil && len(node.Destination) > 0 {
				references = append(references, node)
			}
			return ast.WalkContinue, positions.add(node.Destination, false)
		case *ast.RawHTML:
			return ast.WalkContinue, positions.tags(src, node.Segments)
		case *ast.HTMLBlock:
			return ast.WalkContinue, positions.tags(src, node.Lines())
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return Document{}, err
	}
	for _, image := range references {
		key := &image.Destination[0]
		if dest, ok := positions[key]; ok && links[key] {
			if err := positions.inlineReference(src, image, dest); err != nil {
				return Document{}, err
			}
		}
	}
	for key := range links {
		delete(positions, key)
	}
	d := Document{body: body, images: map[string]Image{}}
	if len(positions) == 0 {
		return d, nil
	}
	if dir == "" {
		return Document{}, fmt.Errorf("local images require --body-file or --body @file")
	}
	if err := d.loadImages(dir, src, positions); err != nil {
		return Document{}, err
	}
	return d, nil
}

func (d *Document) loadImages(dir string, src []byte, positions destinations) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	loaded := map[string]string{}
	for i := range src {
		dest, ok := positions[&src[i]]
		if !ok {
			continue
		}
		name, ok := loaded[dest.path]
		if !ok {
			image, err := readImage(root, dest.path)
			if err != nil {
				return fmt.Errorf("PR image %q: %w", dest.path, err)
			}
			name = image.Name
			loaded[dest.path] = name
			d.images[name] = image
		}
		d.refs = append(d.refs, reference{i, i + dest.length, name, dest})
	}
	if len(d.refs) != len(positions) {
		return fmt.Errorf("cannot locate all Markdown image destinations")
	}
	return nil
}

func readImage(root *os.Root, path string) (Image, error) {
	info, err := root.Stat(path)
	if err != nil {
		return Image{}, err
	}
	if !info.Mode().IsRegular() {
		return Image{}, fmt.Errorf("expected a regular image file")
	}
	data, err := root.ReadFile(path)
	if err != nil {
		return Image{}, err
	}
	media := http.DetectContentType(data)
	ext := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp"}[media]
	if ext == "" && len(data) >= 12 && string(data[4:12]) == "ftypavif" {
		media, ext = "image/avif", "avif"
	}
	if ext == "" {
		return Image{}, fmt.Errorf("unsupported image type %s", media)
	}
	return Image{Name: fmt.Sprintf("%x.%s", sha256.Sum256(data), ext), MediaType: media, Data: data}, nil
}

func (d Document) Publish(ctx context.Context, target Target) (string, error) {
	var out strings.Builder
	urls := map[string]string{}
	last := 0
	for _, ref := range d.refs {
		link, ok := urls[ref.name]
		if !ok {
			uploaded, err := target.Upload(ctx, d.images[ref.name])
			if err != nil {
				return "", fmt.Errorf("upload %s: %w", ref.name, err)
			}
			u, err := url.Parse(uploaded)
			if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
				return "", fmt.Errorf("invalid attachment URL for %s", ref.name)
			}
			link = strings.NewReplacer("(", "%28", ")", "%29").Replace(u.String())
			urls[ref.name] = link
		}
		out.WriteString(d.body[last:ref.start])
		if ref.inline {
			title := ""
			if ref.title != "" {
				title = ` "` + strings.ReplaceAll(ref.title, `"`, "&quot;") + `"`
			}
			link = "](" + link + title + ")"
		}
		if ref.html {
			link = html.EscapeString(link)
		}
		out.WriteString(link)
		last = ref.end
	}
	out.WriteString(d.body[last:])
	return target.Post(ctx, out.String())
}

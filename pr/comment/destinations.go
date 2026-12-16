package comment

import (
	"bytes"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

type destination struct {
	path   string
	length int
	html   bool
}
type destinations map[*byte]destination

func (d destinations) add(raw []byte, isHTML bool) error {
	if len(raw) == 0 {
		return nil
	}
	value := string(raw)
	if isHTML {
		value = html.UnescapeString(value)
	} else {
		value = string(util.UnescapePunctuations(raw))
	}
	if strings.HasPrefix(value, "//") || strings.HasPrefix(value, "#") {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil {
		return err
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		return nil
	}
	if u.Scheme != "" || !filepath.IsLocal(u.Path) {
		return fmt.Errorf("expected a relative image path or HTTP URL, got scheme %q", u.Scheme)
	}
	d[&raw[0]] = destination{u.Path, len(raw), isHTML}
	return nil
}

// Consume whole attributes inside a token so a src inside alt or title is inert.
var attribute = regexp.MustCompile(`([^\s=/<>]+)(?:\s*=\s*("[^"]*"|'[^']*'|[^\s>]+))?`)

func (d destinations) tags(src []byte, lines *text.Segments) error {
	if lines.Len() == 0 {
		return nil
	}
	block := src[lines.At(0).Start:lines.At(lines.Len()-1).Stop]
	z := html.NewTokenizer(bytes.NewReader(block))
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			return nil
		}
		token := block[:len(z.Raw())]
		block = block[len(token):]
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		name, _ := z.TagName()
		if string(name) != "img" {
			continue
		}
		seen := false
		for _, m := range attribute.FindAllSubmatchIndex(token, -1) {
			if !strings.EqualFold(string(token[m[2]:m[3]]), "src") {
				continue
			}
			if seen || m[4] < 0 {
				return fmt.Errorf("invalid img src attribute")
			}
			seen = true
			raw := token[m[4]:m[5]]
			if raw[0] == '"' || raw[0] == '\'' {
				raw = raw[1 : len(raw)-1]
			}
			if err := d.add(raw, true); err != nil {
				return err
			}
		}
	}
}

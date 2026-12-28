package todos

import (
	"regexp"
	"slices"
	"strings"
)

// AttachmentURLPrefix is the dashboard path stored attachments are served from.
// A todo body embeds `<prefix><id>` as a markdown link or image target, which
// only resolves against a running gavel server.
const AttachmentURLPrefix = "/api/todos/attachments/"

// attachmentLinkMarker matches an attachment used as a markdown link or image
// target, which is the only form todo bodies write.
const attachmentLinkMarker = "](" + AttachmentURLPrefix

// HasAttachmentURLs reports whether a body still carries server-relative
// attachment links. Anything outside the dashboard — an agent prompt, a GitHub
// issue — cannot fetch those, so callers use this to decide whether an absolute
// origin is required.
func HasAttachmentURLs(body string) bool {
	return strings.Contains(body, attachmentLinkMarker)
}

// attachmentLink matches a relative or absolute attachment URL starting a token, capturing the
// stored id: a UUID with the extension of the uploaded file, if it had one.
var attachmentLink = regexp.MustCompile(`(?:^|[\s(<\["'])(?:https?://[^/\s()<>"']+)?` + regexp.QuoteMeta(AttachmentURLPrefix) +
	`([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}(?:\.[A-Za-z0-9]+)?)(?:$|[\s)>"'?#.,;\]])`)

// AttachmentIDs returns the ids of the attachments body links, relative or absolute, each
// once and in the order they first appear.
func AttachmentIDs(body string) []string {
	var ids []string
	for {
		match := attachmentLink.FindStringSubmatchIndex(body)
		if match == nil {
			return ids
		}
		if id := body[match[2]:match[3]]; !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
		// Resume at the separator after the id, which may also start the next link.
		body = body[match[3]:]
	}
}

// AbsolutizeAttachmentURLs rewrites the relative attachment links stored in a
// todo body to absolute URLs rooted at origin. It matches only markdown
// link/image targets and is idempotent: once rewritten the link no longer
// carries the relative marker, so a second pass leaves it untouched.
func AbsolutizeAttachmentURLs(body, origin string) string {
	if origin == "" || !HasAttachmentURLs(body) {
		return body
	}
	return strings.ReplaceAll(body, attachmentLinkMarker, "]("+origin+AttachmentURLPrefix)
}

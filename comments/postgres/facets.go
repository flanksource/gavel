package postgres

import (
	"github.com/flanksource/gavel/comments"
	"gorm.io/gorm"
)

// targetKindSQL places a thread of comments c where the inbox does
// (comments.TargetKinds): a region selector is an image, a target beneath
// the scope's files is an image or a file by its extension, anything else a
// page. The pattern has no "?": gorm would read one as a placeholder.
const targetKindSQL = `CASE
	WHEN COALESCE(c.payload->'target'->'selector'->>'kind', '') = 'region' THEN 'image'
	WHEN starts_with(c.target_uri, c.scope_uri || '/files/') THEN
		CASE WHEN c.target_uri ~* '\.(png|jpg|jpeg|gif|webp|avif|bmp|svg)$' THEN 'image' ELSE 'file' END
	ELSE 'page' END`

// whereFacets narrows q, over comments c, to the threads f's include/exclude
// list filters admit.
func whereFacets(q *gorm.DB, f comments.Filter) *gorm.DB {
	facets := []struct {
		expr   string
		values []string
	}{
		{"c.phase", f.Phase},
		{"c.payload->>'status'", f.Status},
		{"c.payload->'author'->>'id'", f.Author},
		{"(" + targetKindSQL + ")", f.Kind},
	}
	for _, facet := range facets {
		include, exclude := comments.SplitFacet(facet.values)
		if len(include) > 0 {
			q = q.Where(facet.expr+" IN ?", include)
		}
		if len(exclude) > 0 {
			q = q.Where(facet.expr+" NOT IN ?", exclude)
		}
	}
	return q
}

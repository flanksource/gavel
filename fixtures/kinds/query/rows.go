package query

import (
	"errors"

	"github.com/flanksource/gavel/fixtures/records"
)

// eachRow calls fn with every row of the step's result, in order: a recorded
// step's one result set read from the store a page at a time (records.Rows.All),
// else every row of every result set, set being its 0-based result set. The
// first error fn returns stops the walk and is returned.
func eachRow(outputs map[string]any, fn func(set, index int, row any) error) error {
	if recorded, ok := outputs["rows"].(*records.Rows); ok {
		index := 0
		var err error
		for row := range recorded.All() {
			if err = fn(0, index, row); err != nil {
				break
			}
			index++
		}
		return errors.Join(err, recorded.Err())
	}
	sets, _ := outputs["resultSets"].([]any)
	for s, set := range sets {
		rows, _ := set.([]any)
		for i, row := range rows {
			if err := fn(s, i, row); err != nil {
				return err
			}
		}
	}
	return nil
}

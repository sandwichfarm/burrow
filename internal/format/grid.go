package format

import "fmt"

// toGrid converts data into a header row and data rows for table/tsv
// rendering. Plan 03-01 implements the []Tabler path only; the
// reflection fallback for structs and []map[string]any lands in 03-03.
//
// Behavior:
//   - data is nil -> headers nil, rows nil, no error.
//   - data is a slice whose element type implements Tabler (including
//     []Tabler, []ConcreteType where ConcreteType implements Tabler):
//     headers come from the first element's Headers(); rows from each
//     element's Row(). An empty slice yields nil headers and nil rows
//     (TSV emits a single empty header line; table emits "(none)").
//   - any other type: returns an error mentioning the unsupported type
//     and pointing to 03-03 for the reflection fallback.
func toGrid(data any) (headers []string, rows [][]string, err error) {
	switch v := data.(type) {
	case nil:
		return nil, nil, nil
	case []Tabler:
		if len(v) == 0 {
			return nil, nil, nil
		}
		headers = v[0].Headers()
		rows = make([][]string, len(v))
		for i, t := range v {
			rows[i] = t.Row()
		}
		return headers, rows, nil
	}
	return nil, nil, fmt.Errorf("grid: unsupported type %T (plan 03-03 adds reflection fallback)", data)
}

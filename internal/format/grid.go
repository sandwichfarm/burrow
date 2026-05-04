package format

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
)

// toGrid converts data into a header row and data rows for table/tsv
// rendering. Two paths:
//
//  1. Rich path: data is nil, or implements the Tabler shape
//     ([]Tabler, []ConcreteType where ConcreteType implements Tabler).
//     Headers come from rows[0].Headers(); rows from each .Row().
//
//  2. Reflection fallback (added in 03-03): data is a map[string]any,
//     []map[string]any, or any struct/slice/map that survives a JSON
//     round-trip. The result is normalized to []map[string]any (or a
//     single map[string]any rendered as a 2-column KEY|VALUE table) and
//     headers are the alphabetically-sorted union of keys.
//
// Behavior:
//   - data is nil → headers nil, rows nil, no error.
//   - data is an empty []Tabler → headers nil, rows nil, no error.
//   - data is a single map[string]any → headers ["KEY", "VALUE"], rows
//     are sorted (k, fmt.Sprintf("%v", v)) pairs.
//   - data is []map[string]any → headers = sorted union of keys; each
//     row fills in "" for missing keys and fmt.Sprintf("%v", value) for
//     present ones.
//   - any other type → JSON round-trip into `any`. If the result is
//     []any of map[string]any items, recurse to the slice case. If the
//     result is map[string]any, recurse to the single-object case.
//     Otherwise return an error.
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
	case map[string]any:
		return singleMapGrid(v)
	case []map[string]any:
		return mapsGrid(v)
	}
	// Reflection: handle typed slices ([]ConcreteType) whose element type
	// implements Tabler without forcing callers to first convert to
	// []Tabler.
	if h, r, ok := tablerSliceToGrid(data); ok {
		return h, r, nil
	}
	// JSON round-trip fallback. Marshal the value, unmarshal into `any`,
	// and recurse based on the resulting concrete type.
	raw, mErr := json.Marshal(data)
	if mErr != nil {
		return nil, nil, fmt.Errorf("grid: json marshal pre-pass: %w", mErr)
	}
	var generic any
	if uErr := json.Unmarshal(raw, &generic); uErr != nil {
		return nil, nil, fmt.Errorf("grid: json unmarshal pre-pass: %w", uErr)
	}
	switch g := generic.(type) {
	case map[string]any:
		return singleMapGrid(g)
	case []any:
		// Each element should be a map[string]any after JSON unmarshal of
		// a struct slice; collect into []map[string]any.
		objs := make([]map[string]any, 0, len(g))
		for _, item := range g {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, nil, fmt.Errorf("grid: cannot tabulate %T (slice contains non-object element %T)", data, item)
			}
			objs = append(objs, m)
		}
		if len(objs) == 0 {
			return nil, nil, nil
		}
		return mapsGrid(objs)
	default:
		return nil, nil, fmt.Errorf("grid: unsupported type %T", data)
	}
}

// tablerSliceToGrid handles the case where data is a typed slice
// ([]ConcreteType) whose element type implements Tabler. Reflection is
// used to walk the slice without forcing callers to convert to []Tabler
// first.
func tablerSliceToGrid(data any) (headers []string, rows [][]string, ok bool) {
	rv := reflect.ValueOf(data)
	if !rv.IsValid() || rv.Kind() != reflect.Slice {
		return nil, nil, false
	}
	tablerType := reflect.TypeOf((*Tabler)(nil)).Elem()
	elemType := rv.Type().Elem()
	if !elemType.Implements(tablerType) {
		return nil, nil, false
	}
	if rv.Len() == 0 {
		return nil, nil, true
	}
	first := rv.Index(0).Interface().(Tabler)
	headers = first.Headers()
	rows = make([][]string, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		rows[i] = rv.Index(i).Interface().(Tabler).Row()
	}
	return headers, rows, true
}

// singleMapGrid renders a single map[string]any as a 2-column KEY|VALUE
// table; rows are sorted by key.
func singleMapGrid(m map[string]any) (headers []string, rows [][]string, err error) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows = make([][]string, len(keys))
	for i, k := range keys {
		rows[i] = []string{k, fmt.Sprintf("%v", m[k])}
	}
	return []string{"KEY", "VALUE"}, rows, nil
}

// mapsGrid renders []map[string]any as headers (alphabetically-sorted
// union of keys) and rows projecting each map onto that header order.
// Missing keys render as "".
func mapsGrid(maps []map[string]any) (headers []string, rows [][]string, err error) {
	if len(maps) == 0 {
		return nil, nil, nil
	}
	keySet := make(map[string]struct{})
	for _, m := range maps {
		for k := range m {
			keySet[k] = struct{}{}
		}
	}
	headers = make([]string, 0, len(keySet))
	for k := range keySet {
		headers = append(headers, k)
	}
	sort.Strings(headers)
	rows = make([][]string, len(maps))
	for i, m := range maps {
		cells := make([]string, len(headers))
		for j, h := range headers {
			if v, ok := m[h]; ok {
				cells[j] = fmt.Sprintf("%v", v)
			}
		}
		rows[i] = cells
	}
	return headers, rows, nil
}

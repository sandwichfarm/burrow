package format

// Tabler is implemented by types that want to control their table
// representation. Slices of types implementing Tabler use the rich path in
// the table and tsv formatters; everything else falls back to a JSON
// round-trip + reflection grid (introduced in 03-03).
type Tabler interface {
	Headers() []string
	Row() []string
}

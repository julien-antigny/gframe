package csv

import "github.com/julien-antigny/gframe"

// Options changes how a CSV file is read. A nil *Options, or the zero
// value of a field, keeps the default behavior.
type Options struct {
	Types map[string]gframe.DType

	// NullValues lists the cell values that are null, such as "NA" or
	// "NULL", in addition to the empty cell.
	NullValues []string

	// Separator separates the cells of a line. It is a comma by default.
	Separator rune
}

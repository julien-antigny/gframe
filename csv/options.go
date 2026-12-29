package csv

import "github.com/julien-antigny/gframe"

// Options changes how a CSV file is read. A nil *Options, or the zero
// value of a field, keeps the default behavior.
type Options struct {
	Types      map[string]gframe.DType
	NullValues []string
	Separator  rune
	NoHeader   bool
}

package csv

import (
	"bytes"
	stdcsv "encoding/csv"
	"slices"
)

type format struct {
	sep   rune
	nulls []string
}

func newFormat(o Options) format {
	sep := o.Separator
	if sep == 0 {
		sep = ','
	}

	return format{sep: sep, nulls: o.NullValues}
}

func (f format) isNull(s string) bool {
	return s == "" || slices.Contains(f.nulls, s)
}

func (f format) newReader(b block) *stdcsv.Reader {
	r := stdcsv.NewReader(bytes.NewReader(b))
	r.Comma = f.sep
	return r
}

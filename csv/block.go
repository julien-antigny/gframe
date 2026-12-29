package csv

import (
	"bytes"
	stdcsv "encoding/csv"
	"errors"
	"fmt"
	"io"

	"github.com/julien-antigny/gframe"
)

// block is a part of a CSV file that ends after a full line.
type block []byte

// toDataFrame converts the rows of b to a DataFrame with the columns of s.
// If skipHeader is true, the first line of b is the header: it is skipped.
func (b block) toDataFrame(
	s schema, skipHeader bool,
) (*gframe.DataFrame, error) {
	r := stdcsv.NewReader(bytes.NewReader(b))
	r.FieldsPerRecord = len(s)
	r.ReuseRecord = true

	if skipHeader {
		if _, err := r.Read(); err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
	}

	// A block has about one row per line end.
	rows := bytes.Count(b, []byte{'\n'})
	builders := make([]columnBuilder, len(s))
	for i, c := range s {
		builder, err := newColumnBuilder(c.dtype, rows)
		if err != nil {
			return nil, err
		}
		builders[i] = builder
	}

	for row := 0; ; row++ {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}

		for i, v := range record {
			if err := builders[i].add(v); err != nil {
				return nil, fmt.Errorf(
					"row %d, column %q: %w", row, s[i].name, err,
				)
			}
		}
	}

	cols := make([]gframe.Column, len(s))
	for i, c := range s {
		col, err := builders[i].build(c.name)
		if err != nil {
			return nil, err
		}
		cols[i] = col
	}
	return gframe.New(cols...)
}

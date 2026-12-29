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
// f says how the cells are written. firstLine is the line number of b
// in the file, used in errors.
func (b block) toDataFrame(
	s schema, f format, skipHeader bool, firstLine int,
) (*gframe.DataFrame, error) {
	r := f.newReader(b)
	r.FieldsPerRecord = len(s)
	r.ReuseRecord = true

	if skipHeader {
		if _, err := r.Read(); err != nil && !errors.Is(err, io.EOF) {
			return nil, shiftLines(err, firstLine-1)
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

	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, shiftLines(err, firstLine-1)
		}

		for i, v := range record {
			if f.isNull(v) {
				builders[i].addNull()
				continue
			}
			if err := builders[i].add(v); err != nil {
				line, _ := r.FieldPos(i)
				return nil, fmt.Errorf(
					"line %d, column %q: %w",
					firstLine-1+line, s[i].name, err,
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

// shiftLines fixes the line numbers of an error from encoding/csv.
// encoding/csv counts the lines from the start of the block. shiftLines
// adds offset, the number of lines before the block, to count them from
// the start of the file. Other errors are returned unchanged.
func shiftLines(err error, offset int) error {
	var pe *stdcsv.ParseError
	if !errors.As(err, &pe) {
		return err
	}
	shifted := *pe
	shifted.StartLine += offset
	shifted.Line += offset
	return &shifted
}

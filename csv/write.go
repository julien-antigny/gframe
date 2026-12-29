package csv

import (
	stdcsv "encoding/csv"
	"fmt"
	"io"
	"os"

	"github.com/julien-antigny/gframe"
)

// Write writes df to the CSV file at path. See WriteTo.
func Write(path string, df *gframe.DataFrame, opts *WriteOptions) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := WriteTo(f, df, opts); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// WriteTo writes df as CSV to w: a header line with the column names,
// then one line per row. opts changes these defaults; it may be nil.
// A list column cannot be written: WriteTo then returns an error.
func WriteTo(w io.Writer, df *gframe.DataFrame, opts *WriteOptions) error {
	if err := writeTo(w, df, opts); err != nil {
		return fmt.Errorf("csv: %w", err)
	}
	return nil
}

func writeTo(w io.Writer, df *gframe.DataFrame, opts *WriteOptions) error {
	var o WriteOptions
	if opts != nil {
		o = *opts
	}

	cw := stdcsv.NewWriter(w)
	if o.Separator != 0 {
		cw.Comma = o.Separator
	}

	// Get the columns and the text function of each one.
	names := df.Columns()
	cols := make([]gframe.Column, len(names))
	texts := make([]func(i int) string, len(names))
	for c, name := range names {
		cols[c] = gframe.Must(df.Column(name))
		text, err := textOf(cols[c])
		if err != nil {
			return err
		}
		texts[c] = text
	}

	if !o.NoHeader {
		if err := cw.Write(names); err != nil {
			return err
		}
	}

	record := make([]string, len(cols))
	for i := range df.NumRows() {
		for c, col := range cols {
			if col.IsNull(i) {
				record[c] = o.NullValue
			} else {
				record[c] = texts[c](i)
			}
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

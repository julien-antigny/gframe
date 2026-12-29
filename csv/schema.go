package csv

import (
	"bytes"
	stdcsv "encoding/csv"
	"errors"
	"io"

	"github.com/julien-antigny/gframe"
)

// sampleRows is the most rows that inferSchema reads to guess the types.
const sampleRows = 10_000

// schema gives the name and the type of each column, in file order.
type schema []column

type column struct {
	name  string
	dtype gframe.DType
}

// inferSchema reads the header of b, then guesses the type of each column
// from its first sampleRows rows. An empty block gives an empty schema.
func inferSchema(b block) (schema, error) {
	r := stdcsv.NewReader(bytes.NewReader(b))

	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	values := make([][]string, len(header)) // non-null values per column
	for range sampleRows {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}

		for i, v := range record {
			if !isNull(v) {
				values[i] = append(values[i], v)
			}
		}
	}

	s := make(schema, len(header))
	for i, name := range header {
		s[i] = column{name: name, dtype: inferType(values[i])}
	}
	return s, nil
}

// isNull reports whether a cell is null.
func isNull(s string) bool { return s == "" }

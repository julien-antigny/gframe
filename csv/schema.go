package csv

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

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

// readHeader reads the first line of b, which holds the column names.
// It returns the names, the rest of b, and the number of lines of the
// header: more than one if a quoted name holds a line end.
// An empty block gives io.EOF.
func readHeader(b block, f format) ([]string, block, int, error) {
	r := f.newReader(b)
	names, err := r.Read()
	if err != nil {
		return nil, nil, 0, err
	}
	end := r.InputOffset()

	// The header takes one line, plus one per line end inside a name.
	header := bytes.TrimSuffix(b[:end], []byte{'\n'})
	return names, b[end:], 1 + countLines(header), nil
}

// inferSchema guesses the type of each column of names from the first
// sampleRows rows of b. b holds data rows only.
func inferSchema(names []string, b block, f format) (schema, error) {
	r := f.newReader(b)
	r.FieldsPerRecord = len(names)

	values := make([][]string, len(names)) // non-null values per column
	for range sampleRows {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}

		for i, v := range record {
			if !f.isNull(v) {
				values[i] = append(values[i], v)
			}
		}
	}

	s := make(schema, len(names))
	for i, name := range names {
		s[i] = column{name: name, dtype: inferType(values[i])}
	}
	return s, nil
}

// withTypes returns s with the types of types, by column name.
// It fails if a name is not a column of s, or if a type is not
// supported.
func (s schema) withTypes(types map[string]gframe.DType) (schema, error) {
	result := slices.Clone(s)
	for _, name := range slices.Sorted(maps.Keys(types)) {
		i := slices.IndexFunc(result, func(c column) bool {
			return c.name == name
		})
		if i < 0 {
			return nil, fmt.Errorf("types: no column %q in the file", name)
		}
		if _, err := newColumnBuilder(types[name], 0); err != nil {
			return nil, fmt.Errorf("types: column %q: %w", name, err)
		}
		result[i].dtype = types[name]
	}
	return result, nil
}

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

// defaultNames returns column_1, column_2, and so on: one name per cell
// of the first line of b. An empty block gives io.EOF.
func defaultNames(b block, f format) ([]string, error) {
	r := f.newReader(b)
	record, err := r.Read()
	if err != nil {
		return nil, err
	}

	names := make([]string, len(record))
	for i := range record {
		names[i] = defaultName(i)
	}
	return names, nil
}

// defaultName returns the name of the column at index i when the file
// gives none: column_1 for the first column.
func defaultName(i int) string {
	return fmt.Sprintf("column_%d", i+1)
}

// cleanNames names the empty columns column_N, where N is their
// position, and fails if two columns have the same name.
func cleanNames(names []string) ([]string, error) {
	seen := make(map[string]bool, len(names))
	for i, name := range names {
		if name == "" {
			name = defaultName(i)
			names[i] = name
		}
		if seen[name] {
			return nil, fmt.Errorf("header: column %q appears twice", name)
		}
		seen[name] = true
	}
	return names, nil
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

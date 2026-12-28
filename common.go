package gframe

import (
	"encoding/binary"
	"math"
	"strconv"
)

// appendKeyBytes appends a binary encoding of row i of col to buf.
// It builds multi-column keys faster than keyOf, which formats numbers as text.
// Numbers, bools and dates have a fixed width. Strings do not, so callers must
// add a null byte between columns.
// Each value starts with a byte that tells if it is null (0) or not (1).
// So a null never has the same key as a value, even the zero value.
// Unsupported types leave buf unchanged, so their rows share the same key.
func appendKeyBytes(buf []byte, col Column, i int) []byte {
	if col.IsNull(i) {
		return append(buf, 0)
	}
	buf = append(buf, 1)

	switch c := col.(type) {
	case *StringColumn:
		return append(buf, c.data[i]...)

	case *Int64Column:
		return binary.LittleEndian.AppendUint64(buf, uint64(c.data[i]))

	case *Float64Column:
		return binary.LittleEndian.AppendUint64(buf, math.Float64bits(c.data[i]))

	case *Float32Column:
		return binary.LittleEndian.AppendUint32(buf, math.Float32bits(c.data[i]))

	case *BoolColumn:
		if c.data[i] {
			return append(buf, 1)
		}
		return append(buf, 0)

	case *DateColumn:
		return binary.LittleEndian.AppendUint64(buf, uint64(c.data[i].UnixNano()))

	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return buf
	}
	return buf
}

// keyOf returns a string key for row i of col, used for grouping and joining.
// Unsupported types return an empty string, so their rows share the same key.
func keyOf(col Column, i int) string {
	switch c := col.(type) {
	case *StringColumn:
		return c.data[i]

	case *Int64Column:
		return strconv.FormatInt(c.data[i], 10)

	case *Float64Column:
		return strconv.FormatFloat(c.data[i], 'g', -1, 64)

	case *Float32Column:
		return strconv.FormatFloat(float64(c.data[i]), 'g', -1, 32)

	case *BoolColumn:
		if c.data[i] {
			return "1"
		}
		return "0"

	case *DateColumn:
		return strconv.FormatInt(c.data[i].UnixNano(), 10)

	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return ""
	}
	return ""
}

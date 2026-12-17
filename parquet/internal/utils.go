package internal

import (
	"strings"

	pq "github.com/parquet-go/parquet-go"
)

type Dtype uint8

const (
	DtSkip Dtype = iota
	DtString
	DtInt64
	DtFloat64
	DtFloat32
	DtBool
	DtDate
)

func DetectType(f pq.Field) Dtype {
	s := f.Type().String()
	switch {
	case strings.HasPrefix(s, "TIMESTAMP"):
		return DtDate
	case s == "STRING":
		return DtString
	// Physical INT64, written by external tools without a logical type.
	case s == "INT64":
		return DtInt64
	// Logical INT(64,...), written by parquet-go for Go int64/uint64.
	case strings.HasPrefix(s, "INT(64,"):
		return DtInt64
	case s == "DOUBLE":
		return DtFloat64
	case s == "FLOAT":
		return DtFloat32
	case s == "BOOLEAN":
		return DtBool
	default:
		return DtSkip
	}
}

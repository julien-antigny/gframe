package internal

import (
	"testing"
	"time"

	pq "github.com/parquet-go/parquet-go"
	"github.com/stretchr/testify/assert"
)

// fieldOf extracts the first field from a schema built from model.
func fieldOf(model any, name string) pq.Field {
	s := pq.SchemaOf(model)
	for _, f := range s.Fields() {
		if f.Name() == name {
			return f
		}
	}
	panic("field not found: " + name)
}

// rawField builds a leaf field with the given parquet-go type.
// It does not use struct tags, so it can create physical types like INT64.
func rawField(t pq.Type) pq.Field {
	s := pq.NewSchema("test", pq.Group{"col": pq.Leaf(t)})
	return s.Fields()[0]
}

func TestDetectType(t *testing.T) {
	type probeRow struct {
		Str  string    `parquet:"str"`
		I64  int64     `parquet:"i64"`
		F64  float64   `parquet:"f64"`
		Flag bool      `parquet:"flag"`
		Ts   time.Time `parquet:"ts"`
		I32  int32     `parquet:"i32"`
	}

	type dataTest struct {
		name  string
		field pq.Field
		want  Dtype
	}

	tests := []dataTest{
		{
			name:  "string",
			field: fieldOf(probeRow{}, "str"),
			want:  DtString,
		},
		{
			name:  "int64 annotated (INT(64,true))",
			field: fieldOf(probeRow{}, "i64"),
			want:  DtInt64,
		},
		{
			name:  "int64 physical (INT64)",
			field: rawField(pq.Int64Type),
			want:  DtInt64,
		},
		{
			name:  "float64 (DOUBLE)",
			field: fieldOf(probeRow{}, "f64"),
			want:  DtFloat64,
		},
		{
			name:  "bool (BOOLEAN)",
			field: fieldOf(probeRow{}, "flag"),
			want:  DtBool,
		},
		{
			name:  "timestamp nanos",
			field: fieldOf(probeRow{}, "ts"),
			want:  DtDate,
		},
		{
			name:  "int32 skipped",
			field: fieldOf(probeRow{}, "i32"),
			want:  DtSkip,
		},
		{
			name:  "float32 (FLOAT)",
			field: rawField(pq.FloatType),
			want:  DtFloat32,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, DetectType(tt.field))
		})
	}
}

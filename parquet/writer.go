// Package parquet: writer support.
package parquet

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/julien-antigny/gframe"

	pq "github.com/parquet-go/parquet-go"
)

// schemaFor returns the Parquet schema that matches the columns of df.
func schemaFor(df *gframe.DataFrame) (*pq.Schema, error) {
	group := pq.Group{}

	for _, name := range df.Columns() {
		col, err := df.Column(name)
		if err != nil {
			return nil, err
		}

		var node pq.Node
		switch col.Type() {
		case gframe.Int64:
			node = pq.Leaf(pq.Int64Type)
		case gframe.Float64:
			node = pq.Leaf(pq.DoubleType)
		case gframe.Float32:
			node = pq.Leaf(pq.FloatType)
		case gframe.Bool:
			node = pq.Leaf(pq.BooleanType)
		case gframe.String:
			node = pq.String()
		case gframe.Date:
			node = pq.Timestamp(pq.Microsecond)
		default:
			return nil, fmt.Errorf(
				"parquet: unsupported column type for %q", name,
			)
		}

		group[name] = pq.Optional(node)
	}

	return pq.NewSchema("gframe", group), nil
}

// fillColumn writes the values of col into rows, at the position of leaf.
func fillColumn(rows []pq.Row, leaf pq.LeafColumn, col gframe.Column) error {
	idx := leaf.ColumnIndex
	defLevel := leaf.MaxDefinitionLevel

	switch c := col.(type) {
	case *gframe.Int64Column:
		for i, v := range c.Data() {
			if c.IsNull(i) {
				rows[i][idx] = pq.NullValue().Level(0, 0, idx)
				continue
			}
			rows[i][idx] = pq.Int64Value(v).Level(0, defLevel, idx)
		}
		return nil

	case *gframe.Float64Column:
		for i, v := range c.Data() {
			if c.IsNull(i) {
				rows[i][idx] = pq.NullValue().Level(0, 0, idx)
				continue
			}
			rows[i][idx] = pq.DoubleValue(v).Level(0, defLevel, idx)
		}
		return nil

	case *gframe.Float32Column:
		for i, v := range c.Data() {
			if c.IsNull(i) {
				rows[i][idx] = pq.NullValue().Level(0, 0, idx)
				continue
			}
			rows[i][idx] = pq.FloatValue(v).Level(0, defLevel, idx)
		}
		return nil

	case *gframe.BoolColumn:
		for i, v := range c.Data() {
			if c.IsNull(i) {
				rows[i][idx] = pq.NullValue().Level(0, 0, idx)
				continue
			}
			rows[i][idx] = pq.BooleanValue(v).Level(0, defLevel, idx)
		}
		return nil

	case *gframe.StringColumn:
		for i, v := range c.Data() {
			if c.IsNull(i) {
				rows[i][idx] = pq.NullValue().Level(0, 0, idx)
				continue
			}
			rows[i][idx] = pq.ByteArrayValue([]byte(v)).Level(0, defLevel, idx)
		}
		return nil

	case *gframe.DateColumn:
		for i, v := range c.Data() {
			if c.IsNull(i) {
				rows[i][idx] = pq.NullValue().Level(0, 0, idx)
				continue
			}
			rows[i][idx] = pq.Int64Value(v.UnixMicro()).Level(0, defLevel, idx)
		}
		return nil

	case *gframe.ListInt64Column, *gframe.ListFloat64Column,
		*gframe.ListFloat32Column, *gframe.ListStringColumn,
		*gframe.ListBoolColumn, *gframe.ListDateColumn:
		// unreachable: schemaFor already rejects list columns.
	}

	panic(fmt.Sprintf("fillColumn: unsupported column type %T", col))
}

// rowsFor converts each row of df to a Parquet row.
// Columns are placed at the index set by schema.
func rowsFor(df *gframe.DataFrame, schema *pq.Schema) ([]pq.Row, error) {
	cols := df.Columns()

	rows := make([]pq.Row, df.NumRows())
	for i := range rows {
		rows[i] = make(pq.Row, len(cols))
	}

	for _, name := range cols {
		leaf, ok := schema.Lookup(name)
		if !ok {
			return nil, fmt.Errorf(
				"parquet: column %q not found in schema", name,
			)
		}

		col, err := df.Column(name)
		if err != nil {
			return nil, err
		}

		if err := fillColumn(rows, leaf, col); err != nil {
			return nil, err
		}
	}

	return rows, nil
}

// WriteTo writes df to w as a single row group.
func WriteTo(w io.Writer, df *gframe.DataFrame) error {
	schema, err := schemaFor(df)
	if err != nil {
		return err
	}

	rows, err := rowsFor(df, schema)
	if err != nil {
		return err
	}

	writer := pq.NewGenericWriter[any](w, schema)
	if _, err := writer.WriteRows(rows); err != nil {
		return err
	}

	return writer.Close()
}

// Write writes df to a Parquet file at path, as a single row group.
// It creates the file, or overwrites it if it exists.
func Write(path string, df *gframe.DataFrame) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := WriteTo(f, df); err != nil {
		return errors.Join(err, f.Close())
	}

	return f.Close()
}

package gframe

import (
	"fmt"
	"reflect"
	"time"
)

var timeType = reflect.TypeOf(time.Time{})

// FromStructList creates a DataFrame from a slice of structs.
// Use the `gframe` tag to rename a field, or `gframe:"-"` to ignore it.
// It returns an error if a field type is not supported.
func FromStructList[T any](list []T) (*DataFrame, error) {
	if len(list) == 0 {
		return &DataFrame{}, nil
	}

	fields, err := readStructInfo(list[0])
	if err != nil {
		return nil, err
	}

	dfColumns := make([]Column, len(fields))

	for i, field := range fields {
		switch {
		case field.typ == timeType:
			values := make([]time.Time, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				values[rowIndex] = row.Field(field.index).Interface().(time.Time)
			}

			dfColumns[i] = DateCol(field.name, values)

		case field.typ.Kind() == reflect.String:
			values := make([]string, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				values[rowIndex] = row.Field(field.index).String()
			}

			dfColumns[i] = StringCol(field.name, values)

		case field.typ.Kind() == reflect.Bool:
			values := make([]bool, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				values[rowIndex] = row.Field(field.index).Bool()
			}

			dfColumns[i] = BoolCol(field.name, values)

		case field.typ.Kind() == reflect.Int64:
			values := make([]int64, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				values[rowIndex] = row.Field(field.index).Int()
			}

			dfColumns[i] = Int64Col(field.name, values)

		case field.typ.Kind() == reflect.Float64:
			values := make([]float64, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				values[rowIndex] = row.Field(field.index).Float()
			}

			dfColumns[i] = Float64Col(field.name, values)

		case field.typ.Kind() == reflect.Float32:
			values := make([]float32, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				values[rowIndex] = float32(row.Field(field.index).Float())
			}

			dfColumns[i] = Float32Col(field.name, values)

		case field.typ.Kind() == reflect.Slice &&
			field.typ.Elem().Kind() == reflect.Int64:
			values := make([][]int64, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				fv := row.Field(field.index)
				elems := make([]int64, fv.Len())
				for k := range elems {
					elems[k] = fv.Index(k).Int()
				}
				values[rowIndex] = elems
			}

			dfColumns[i] = ListInt64Col(field.name, values)

		case field.typ.Kind() == reflect.Slice &&
			field.typ.Elem().Kind() == reflect.Float64:
			values := make([][]float64, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				fv := row.Field(field.index)
				elems := make([]float64, fv.Len())
				for k := range elems {
					elems[k] = fv.Index(k).Float()
				}
				values[rowIndex] = elems
			}

			dfColumns[i] = ListFloat64Col(field.name, values)

		case field.typ.Kind() == reflect.Slice &&
			field.typ.Elem().Kind() == reflect.Float32:
			values := make([][]float32, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				fv := row.Field(field.index)
				elems := make([]float32, fv.Len())
				for k := range elems {
					elems[k] = float32(fv.Index(k).Float())
				}
				values[rowIndex] = elems
			}

			dfColumns[i] = ListFloat32Col(field.name, values)

		case field.typ.Kind() == reflect.Slice &&
			field.typ.Elem().Kind() == reflect.String:
			values := make([][]string, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				fv := row.Field(field.index)
				elems := make([]string, fv.Len())
				for k := range elems {
					elems[k] = fv.Index(k).String()
				}
				values[rowIndex] = elems
			}

			dfColumns[i] = ListStringCol(field.name, values)

		case field.typ.Kind() == reflect.Slice &&
			field.typ.Elem().Kind() == reflect.Bool:
			values := make([][]bool, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				fv := row.Field(field.index)
				elems := make([]bool, fv.Len())
				for k := range elems {
					elems[k] = fv.Index(k).Bool()
				}
				values[rowIndex] = elems
			}

			dfColumns[i] = ListBoolCol(field.name, values)

		case field.typ.Kind() == reflect.Slice &&
			field.typ.Elem() == timeType:
			values := make([][]time.Time, len(list))

			for rowIndex := range list {
				row := reflect.ValueOf(list[rowIndex])
				fv := row.Field(field.index)
				elems := make([]time.Time, fv.Len())
				for k := range elems {
					elems[k] = fv.Index(k).Interface().(time.Time)
				}
				values[rowIndex] = elems
			}

			dfColumns[i] = ListDateCol(field.name, values)

		default:
			return nil, fmt.Errorf(
				"type %q not supported",
				field.typ.Kind(),
			)
		}
	}

	return New(dfColumns...)
}

type fieldInfo struct {
	index int
	name  string
	typ   reflect.Type
}

type columnBuilder struct {
	name   string
	index  int
	values reflect.Value
}

func readStructInfo[T any](structure T) ([]fieldInfo, error) {
	structType := reflect.TypeOf(structure)

	if structType.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", structType.Kind())
	}

	fields := make([]fieldInfo, 0, structType.NumField())

	for i := range structType.NumField() {
		field := structType.Field(i)

		if !field.IsExported() {
			continue
		}

		tag := field.Tag.Get("gframe")
		if tag == "-" {
			continue
		}

		name := field.Name
		if tag != "" {
			name = tag
		}

		switch {
		case field.Type == timeType:
		case field.Type.Kind() == reflect.String,
			field.Type.Kind() == reflect.Bool,
			field.Type.Kind() == reflect.Int64,
			field.Type.Kind() == reflect.Float32,
			field.Type.Kind() == reflect.Float64:
		case field.Type.Kind() == reflect.Slice &&
			field.Type.Elem().Kind() == reflect.Int64,
			field.Type.Kind() == reflect.Slice &&
				field.Type.Elem().Kind() == reflect.Float64,
			field.Type.Kind() == reflect.Slice &&
				field.Type.Elem().Kind() == reflect.Float32,
			field.Type.Kind() == reflect.Slice &&
				field.Type.Elem().Kind() == reflect.String,
			field.Type.Kind() == reflect.Slice &&
				field.Type.Elem().Kind() == reflect.Bool,
			field.Type.Kind() == reflect.Slice &&
				field.Type.Elem() == timeType:

		default:
			return nil, fmt.Errorf(
				"unsupported field %q of type %s",
				field.Name,
				field.Type,
			)
		}

		fields = append(fields, fieldInfo{
			index: i,
			name:  name,
			typ:   field.Type,
		})
	}

	return fields, nil
}

// Package csv reads CSV files into GFrame DataFrames, on all cores, and
// writes DataFrames as CSV.
//
//	df, err := csv.Read("orders.csv", nil)
//
//	df, err := csv.Read("cities.csv", &csv.Options{
//		Separator:  ';',
//		NullValues: []string{"NA"},
//		Types:      map[string]gframe.DType{"zip": gframe.String},
//	})
//
//	err := csv.Write("out.csv", df, nil)
//
// # Column names
//
// The first line gives the column names. An empty name becomes column_N,
// N being its position. Two columns with the same name are an error.
// With Options.NoHeader, the columns are column_1, column_2, and so on.
//
// # Types
//
// The type of each column is guessed from the first rows: bool, int64,
// float64, date or string. Options.Types forces it, for example to keep
// the zeros of a code like 007, or when a later value does not fit.
//
// # Nulls
//
// An empty cell, or a value of Options.NullValues, is null. A column with
// only nulls is a string column.
//
// # Errors
//
// Errors give the line in the file and the column:
//
//	csv: line 1042, column "amount": cannot parse "12,5" as float64
//
// # Writing
//
// Write and WriteTo write a header line, then one line per row. A null is
// written as WriteOptions.NullValue, an empty cell by default. A list
// column cannot be written.
//
// # Limits
//
// Empty lines are skipped. In a file with a single column, a line that
// holds only a null is empty, so it is lost without an error.
//
// An empty string is written as an empty cell, so it is read back as a
// null.
package csv

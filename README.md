# GFrame

> Fast and simple columnar DataFrame made for Go.

## Install

Requires Go 1.26 or later.

```sh
go get github.com/julien-antigny/gframe
```

## Example

Find the total and average amount of paid orders for each customer:

```go
package main

import (
	"fmt"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"
	"github.com/julien-antigny/gframe/parquet"
)

func main() {
	totals, err := parquet.ScanParquet("orders.parquet").
		Filter(lazy.Col("status").Eq("paid")).
		GroupBy("customer").
		Agg(
			gframe.SumAgg("amount", "total"),
			gframe.MeanAgg("amount", "average"),
		).
		Collect()
	if err != nil {
		panic(err)
	}

	fmt.Println(totals)
}
```

Output:

```text
┌──────────┬───────┬─────────┐
│ customer │ total │ average │
├──────────┼───────┼─────────┤
│ alice    │ 20.50 │ 10.25   │
│ bob      │ 30.00 │ 30.00   │
│ carol    │ 60.00 │ 30.00   │
└──────────┴───────┴─────────┘
```

## Three ways to use GFrame

| API      | Use it to                                       | Errors             |
| -------- | ----------------------------------------------- | ------------------ |
| Classic  | run operations one by one                       | after each step    |
| Pipeline | chain operations on data in memory              | once, in `Result`  |
| Lazy     | query Parquet files and read only what you need | once, in `Collect` |

### Classic

```go
paid, err := df.Filter(gframe.Col("status").Equal("paid"))
if err != nil {
    return err
}

top, err := paid.Sort("amount", false) // descending
```

### Pipeline

```go
top, err := df.Pipe().
    Filter(gframe.Col("status").Equal("paid")).
    Sort("amount", false).
    Head(10).
    Result()
```

### Lazy

```go
paid, err := parquet.ScanParquet("orders.parquet").
    Filter(lazy.Col("status").Eq("paid")).
    Select("customer", "amount").
    Collect()
```

If the result is too large for memory, use `CollectChunks` to process it in
parts, or `parquet.WriteStream` to write it to a file.

## Features

- **Columns:** `int64`, `float64`, `float32`, `string`, `bool`, `time.Time` and
  lists of these types. All can be nullable.
- **Rows:** filter, sort, join, concat, remove duplicates, drop nulls.
- **Groups:** count, sum, mean, min, max, distinct count.
- **Computed columns:** arithmetic, comparisons, shift, cumulative sum, custom
  functions.
- **Input and output:** Parquet, Go structs (input only), JSON (output only).

## Documentation

See the [guide](doc/guide.md) for all features with examples.

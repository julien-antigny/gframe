# GFrame guide

This guide describes the features of GFrame with examples.
For a short introduction, see the [README](../README.md).

The examples use a table of orders with the columns `order_id` (int64),
`customer_id` (string), `amount` (float64), `status` (string) and
`created_at` (time.Time).

## Contents

- [Immutability](#immutability)
- [Read a Parquet file](#read-a-parquet-file)
- [Write a Parquet file](#write-a-parquet-file)
- [Read a CSV file](#read-a-csv-file)
- [Write a CSV file](#write-a-csv-file)
- [Lazy evaluation (Parquet)](#lazy-evaluation-parquet)
- [Build a DataFrame manually](#build-a-dataframe-manually)
- [List columns](#list-columns)
- [Build a DataFrame from a slice of structs](#build-a-dataframe-from-a-slice-of-structs)
- [Filter](#filter)
- [Select columns](#select-columns)
- [Rename a column](#rename-a-column)
- [Sort](#sort)
- [MultiSort](#multisort)
- [Head](#head)
- [Drop nulls](#drop-nulls)
- [Remove duplicate rows](#remove-duplicate-rows)
- [GroupBy & Aggregation](#groupby--aggregation)
- [Concat](#concat)
- [Join](#join)
- [Shift / ShiftOver](#shift--shiftover)
- [CumSum / CumSumOver](#cumsum--cumsumover)
- [Column transforms](#column-transforms)
- [String column concatenation](#string-column-concatenation)
- [Apply a function to a column](#apply-a-function-to-a-column)
- [Apply over N columns manually](#apply-over-n-columns-manually)
- [Column statistics](#column-statistics)
- [Extract column values](#extract-column-values)
- [Export to JSON](#export-to-json)
- [Add a computed column](#add-a-computed-column)
- [Pipeline](#pipeline)
- [Handle errors with Must](#handle-errors-with-must)

## Immutability

Every `DataFrame` method returns a new `*DataFrame`. The original never changes.

```go
filtered, err := df.Filter(gframe.Col("status").Eq("paid"))
// df is unchanged; filtered is a distinct DataFrame
renamed, err  := df.Rename("customer_id", "cid")
// df still has "customer_id"; renamed has "cid"
```

Columns can be shared between DataFrames. `Select`, `Rename` and `AddColumn` reuse
the existing columns, while `Filter`, `Sort` and `Join` create new ones.
Never modify the slice returned by `Data()` or `Collect`.

## Read a Parquet file

Supported column types: `STRING`, `INT64`, `DOUBLE`, `FLOAT`, `BOOLEAN`,
`TIMESTAMP`. Other columns, including nested ones, are skipped when reading.
[List columns](#list-columns) cannot be written to Parquet and return an error.

The second argument is the maximum number of rows to read.

```go
df, err := parquet.Read("orders.parquet", 3_000_000)
```

Use `ReadColumns` to read only some columns. The others are not read from disk.

```go
df, err := parquet.ReadColumns("orders.parquet", 3_000_000, "customer_id", "amount")
```

Use `ReadFrom` to read from any `io.ReaderAt`, such as an in-memory buffer:

```go
df, err := parquet.ReadFrom(r, size, 3_000_000)
```

## Write a Parquet file

```go
err := parquet.Write("orders.parquet", df) // to a file
err  = parquet.WriteTo(w, df)              // to any io.Writer
```

Both write a single row group. To write several, use `NewSinkWriter` and call
`WriteChunk` once per row group, or use [`WriteStream`](#lazy-evaluation-parquet).

## Read a CSV file

The type of each column is guessed from the first rows. Empty cells are null.

```go
df, err := csv.Read("orders.csv", nil)
```

`Options` changes the defaults. `Types` forces the type of a column, for
example to keep the zeros of a code like `007`:

```go
df, err := csv.Read("cities.csv", &csv.Options{
	Separator:  ';',
	NullValues: []string{"NA"},
	Types:      map[string]gframe.DType{"zip": gframe.String},
})
```

Use `ReadFrom` to read from any `io.Reader`. See the
[package doc](https://pkg.go.dev/github.com/julien-antigny/gframe/csv) for
all the rules.

## Write a CSV file

```go
err := csv.Write("orders.csv", df, nil) // to a file
err  = csv.WriteTo(w, df, nil)          // to any io.Writer
```

`WriteOptions` changes the separator, removes the header, or writes nulls
as a given text:

```go
err := csv.Write("orders.csv", df, &csv.WriteOptions{
	Separator: ';',
	NullValue: "NA",
})
```

[List columns](#list-columns) cannot be written to CSV and return an error.

## Lazy evaluation (Parquet)

A `LazyFrame` does not run anything until you call `Collect()`. `Filter`,
`Select`, `GroupBy` and `Agg` only build a query plan. `Collect()` optimizes the
plan before reading data:

- it merges filters and removes the useless ones;
- it reads only the columns it needs;
- it skips Parquet row groups that cannot match the filter.

```go
df, err := parquet.Scan("orders.parquet").
    Filter(lazy.Col("status").Eq("paid")).
    Select("customer_id", "amount").
    Collect()
```

Build expressions with `lazy.Col` and `lazy.Lit`. They only work with a
`LazyFrame`. Use `gframe.Col` to filter a `DataFrame`.

```go
lazy.Col("amount").Gt(10.0).And(lazy.Col("status").Eq("paid"))
lazy.Col("a").Add(lazy.Col("b")).Gt(5) // arithmetic is supported
```

Call `Limit` to read only the first rows. `Limit(0)` gives only the schema.

```go
parquet.Scan("orders.parquet")              // all rows
parquet.Scan("orders.parquet").Limit(1_000) // first 1,000 rows
parquet.Scan("orders.parquet").Limit(0)     // schema only
```

Call `df.Lazy()` to turn an existing `*DataFrame` into a `LazyFrame`.

`GroupBy` and `Agg` use the same aggregations as the eager API
(`SumAgg`, `CountAgg`, `MeanAgg`, ...):

```go
totals, err := parquet.Scan("orders.parquet").
    GroupBy("customer_id").
    Agg(gframe.SumAgg("amount", "total_amount")).
    Collect()
```

Use `CollectChunks` when the result is too large for memory. With `Filter` and
`Select`, it calls your function once per Parquet row group. With `GroupBy`, it
reads the file chunk by chunk and calls your function once with the final result.

```go
err := parquet.Scan("orders.parquet").
    Filter(lazy.Col("status").Eq("paid")).
    Select("customer_id", "amount").
    CollectChunks(func(chunk *gframe.DataFrame) error {
        // process chunk
        return nil
    })
```

Use `parquet.WriteStream` to write the result of a `LazyFrame` to a Parquet
file, with one row group per chunk:

```go
err := parquet.WriteStream(
    parquet.Scan("orders.parquet").
        Filter(lazy.Col("status").Eq("paid")).
        Select("customer_id", "amount"),
    "paid_orders.parquet",
)
```

## Build a DataFrame manually

```go
df, err := gframe.New(
    gframe.Int64Col("order_id",    []int64{1, 2, 3}),
    gframe.StringCol("customer_id", []string{"alice", "bob", "alice"}),
    gframe.Float64Col("amount",    []float64{12.5, 30.0, 8.0}),
    gframe.StringCol("status",    []string{"paid", "pending", "paid"}),
)
```

Nullable variants are available for every type:

```go
gframe.Float64ColNullable("amount", data, isValid) // null when isValid[i] is false
```

## List columns

Each value of a list column is a list. The constructors are `ListInt64Col`,
`ListFloat64Col`, `ListFloat32Col`, `ListStringCol`, `ListBoolCol` and
`ListDateCol`, each with a `...Nullable` variant. A whole list can be null, but
its elements cannot.

```go
df, err := gframe.New(
    gframe.Int64Col("order_id", []int64{1, 2}),
    gframe.ListStringCol("tags", [][]string{{"gift", "urgent"}, {}}),
)
```

You can store and move list columns, but not compute on them.

- **Supported:** `Filter` on another column, `Slice`, `Concat`, `Sort` by another
  column, `Shift`, `ShiftOver`, `Join` on another column, `WriteSliceAsJSON` and
  `FromStructList`.
- **Not supported** (returns an error): arithmetic, comparisons, `Cast`, `CumSum`,
  `Sum`, `Mean`, `Min`, `Max`, `gframe.Unique`, sort, group-by and join keys,
  aggregation inputs, lazy expressions and Parquet.

## Build a DataFrame from a slice of structs

`FromStructList` creates one column per exported field. Supported field types are
`string`, `bool`, `int64`, `float64`, `float32`, `time.Time` and slices of these
types, which become [list columns](#list-columns). Other types return an error.

```go
type Order struct {
    OrderID    int64
    CustomerID string
    Amount     float64
    Status     string
    Tags       []string // becomes a ListStringColumn
    Internal   string   `gframe:"-"`   // ignored
    Currency   string   `gframe:"ccy"` // column named "ccy"
}

df, err := gframe.FromStructList([]Order{
    {OrderID: 1, CustomerID: "alice", Amount: 12.5, Status: "paid", Tags: []string{"gift"}},
    {OrderID: 2, CustomerID: "bob", Amount: 30.0, Status: "pending"},
})
```

Unexported fields are ignored. An empty slice returns an empty `*DataFrame`.

## Filter

```go
// Equality and numeric comparisons (Gt, Lt on numeric and date columns)
paid, err := df.Filter(gframe.Col("status").Eq("paid"))
big,  err := df.Filter(gframe.Col("amount").Gt(10.0))

// String predicates
hits, err := df.Filter(gframe.Col("status").Contains("aid"))
hits, err  = df.Filter(gframe.Col("status").HasPrefix("p"))
hits, err  = df.Filter(gframe.Col("status").HasSuffix("d"))

// Membership test
active, err := df.Filter(gframe.Col("status").In("paid", "shipped"))

// Logical operators: And, Or, Not
result, err := df.Filter(
    gframe.And(
        gframe.Col("status").Eq("paid"),
        gframe.Col("amount").Gt(10.0),
    ),
)
result, err = df.Filter(
    gframe.Or(
        gframe.Col("status").Eq("paid"),
        gframe.Col("status").Eq("shipped"),
    ),
)
result, err = df.Filter(gframe.Not(gframe.Col("status").Eq("cancelled")))
```

> **Note:** `Gt` and `Lt` are not supported on string columns and return an error.
> Use `Contains`, `HasPrefix`, or `HasSuffix` for string matching.

## Select columns

```go
slim, err := df.Select("customer_id", "amount")
```

## Rename a column

```go
df, err := df.Rename("customer_id", "cid")
```

## Sort

Supports all scalar column types: `int64`, `float64`, `float32`, `string`,
`bool` (false < true), `time.Time`. The sort is stable. A
[list column](#list-columns) cannot be the sort key, but it is
reordered with the other columns.

```go
byAmount, err := df.Sort("amount", false)      // descending
byDate, err := df.Sort("created_at", true)     // ascending
```

## MultiSort

Sorts by several columns. The first key is the most important. The next keys are
used for equal rows.

```go
res, err := df.MultiSort(
    gframe.SortKey{Column: "status", Asc: true},
    gframe.SortKey{Column: "amount", Asc: false},
)
```

## Head

```go
top5, err := df.Head(5)
```

## Drop nulls

Removes every row that contains a null.

```go
clean, err := df.DropNulls()
```

## Remove duplicate rows

```go
distinct, err := df.Unique()              // compare all columns
distinct, err  = df.Unique("customer_id") // compare only customer_id
```

## GroupBy & Aggregation

`GroupBy` accepts one or more columns. Groups keep their order of first appearance.

```go
// Count orders per customer
result, err := df.GroupBy("customer_id").Agg(
    gframe.CountAgg("nb_orders"),
)

// Multiple aggregations
result, err = df.GroupBy("customer_id").Agg(
    gframe.CountAgg("nb_orders"),
    gframe.SumAgg("amount", "total_amount"),
    gframe.MeanAgg("amount", "avg_amount"),
    gframe.MinAgg("amount", "min_amount"),
    gframe.MaxAgg("amount", "max_amount"),
)

// Group by several columns
result, err = df.GroupBy("customer_id", "status").Agg(
    gframe.SumAgg("amount", "total_amount"),
)

// Number of distinct values (string and int64 columns)
result, err = df.GroupBy("status").Agg(
    gframe.NUniqueAgg("customer_id", "nb_customers"),
)

// Date aggregations
result, err = df.GroupBy("customer_id").Agg(
    gframe.MinDateAgg("created_at", "first_order"),
    gframe.MaxDateAgg("created_at", "last_order"),
)
```

## Concat

Adds the rows of `df2` after those of `df1`. Both must have the same column names
and types, in any order.

```go
all, err := df1.Concat(df2)
```

## Join

The join type is required. If both sides have other columns with the same name,
use `Rename` before joining.

```go
joined, err := orders.Join(customers, "customer_id", gframe.InnerJoin)
joined, err  = orders.Join(customers, "customer_id", gframe.LeftJoin)
joined, err  = orders.Join(customers, "customer_id", gframe.RightJoin)
joined, err  = orders.Join(customers, "customer_id", gframe.FullOuter)
```

## Shift / ShiftOver

`Shift` moves values by n rows. `n > 0` gives the previous value (lag) and `n < 0`
the next value (lead). Rows without a source value are null.

```go
lagged,  err := gframe.Shift("prev_amount", col, 1)  // lag
leading, err := gframe.Shift("next_amount", col, -1) // lead
```

`ShiftOver` does the same within each group. Values never move from one group to
another.

```go
shifted, err := gframe.ShiftOver("prev_amount", col, 1, groupCol)
df, err = df.AddColumn(shifted)
```

## CumSum / CumSumOver

`CumSum` returns the running sum of a column. Nulls stay null and do not change
the sum. `CumSumOver` restarts the sum for each group. Supported types are
`int64`, `float64`, `float32` and `bool` (true counts as 1).

```go
running, err := gframe.CumSum("running_amount", col)
perGroup, err := gframe.CumSumOver("running_amount", col, groupCol)
```

## Column transforms

Arithmetic between columns, row by row. If any value in a row is null, the result
is null.

```go
sum,  err := gframe.Add("total", col1, col2, col3)  // n columns
prod, err := gframe.Mul("weight", col1, col2)
diff, err := gframe.Sub("delta", col1, col2)
quot, err := gframe.Div("ratio", col1, col2)        // zero divisor -> null
```

Maximum, minimum and mean of each row. Nulls are skipped. A row is null only if
all its values are null.

```go
mx,   err := gframe.RowMax("high", col1, col2, col3)
mn,   err := gframe.RowMin("low",  col1, col2, col3)
mean, err := gframe.RowMean("avg", col1, col2, col3)
```

Conversion between numeric types. Casting `float64` to `int64` drops the
fractional part.

```go
asFloat, err := gframe.Cast[float64]("amount_f", intCol)
asInt,   err := gframe.Cast[int64]("qty", floatCol)
```

Comparisons between two columns. They return a `BoolColumn`. If either value is
null, the result is null.

```go
eq,  err := gframe.Eq("is_match", a, b)
gt,  err := gframe.Gt("a_gt_b", a, b)
lt,  err := gframe.Lt("a_lt_b", a, b)
gte, err := gframe.Gte("a_gte_b", a, b)
lte, err := gframe.Lte("a_lte_b", a, b)
```

## String column concatenation

Joins the values of several string columns with a separator, row by row. If any
value in a row is null, the result is null.

```go
full, err := gframe.ConcatStr("full_name", " ", firstCol, lastCol)
// ["john doe", "jane smith", ...]

slug, err := gframe.ConcatStr("slug", "-", regionCol, codeCol)
// ["eu-FR", "us-NY", ...]
```

## Apply a function to a column

`Apply`, `ApplyOr` and `ApplyOrNull` call a function on each non-null value and
return a new column. Null values stay null.

```go
// Apply: stops at the first error and returns it.
parsed, err := gframe.Apply[string, int64]("qty", col, func(s string) (int64, error) {
    return strconv.ParseInt(s, 10, 64)
})

// ApplyOr: on error, the row gets the default value.
safe, err := gframe.ApplyOr[string, int64]("qty", col, 0, func(s string) (int64, error) {
    return strconv.ParseInt(s, 10, 64)
})

// ApplyOrNull: on error, the row is null.
nullable, err := gframe.ApplyOrNull[string, int64]("qty", col, func(s string) (int64, error) {
    return strconv.ParseInt(s, 10, 64)
})
```

These functions make one function call per row. For simple arithmetic, `Add`,
`Mul`, `Sub` and `Div` are faster.

Supported types: `int64`, `float64`, `string`, `bool`, `time.Time`.

`Apply2`, `Apply2Or` and `Apply2OrNull` do the same with two columns. If either
value is null, the result is null.

```go
// Apply2: stops at the first error and returns it.
tax, err := gframe.Apply2[float64, float64, float64]("tax", amountCol, rateCol,
    func(amount, rate float64) (float64, error) {
        return amount * rate, nil
    },
)

// Apply2Or: on error, the row gets the default value.
ratio, err := gframe.Apply2Or[float64, float64, float64]("ratio", a, b, -1,
    func(x, y float64) (float64, error) {
        if y == 0 {
            return 0, fmt.Errorf("division by zero")
        }
        return x / y, nil
    },
)

// Apply2OrNull: on error, the row is null.
ratio, err = gframe.Apply2OrNull[float64, float64, float64]("ratio", a, b,
    func(x, y float64) (float64, error) {
        if y == 0 {
            return 0, fmt.Errorf("division by zero")
        }
        return x / y, nil
    },
)
```

## Apply over N columns manually

For more than two columns, or for the best performance, write the loop yourself
with `Collect` or `Data()`.

```go
ac := amountCol.(*gframe.Float64Column)
rc := rateCol.(*gframe.Float64Column)
dc := discountCol.(*gframe.Float64Column)

// Data returns the values of the column without a copy.
amounts, rates, discounts := ac.Data(), rc.Data(), dc.Data()

out   := make([]float64, len(amounts))
valid := make([]bool, len(amounts))
for i := range amounts {
    if ac.IsNull(i) || rc.IsNull(i) || dc.IsNull(i) {
        continue
    }
    out[i]   = amounts[i] * rates[i] * (1 - discounts[i])
    valid[i] = true
}

result, err := gframe.Float64ColNullable("result", out, valid)
```

## Column statistics

```go
col, err := df.Column("amount")
if err != nil {
	panic(err)
}

total, err := gframe.Sum[float64](col)
avg, err := gframe.Mean(col) // always a float64
lowest, err := gframe.Min[float64](col)
highest, err := gframe.Max[float64](col)

// Distinct values, in order of first appearance
vals, err := gframe.Unique[float64](col)
```

## Extract column values

```go
col, err := df.Column("amount")
if err != nil {
	panic(err)
}

// With a type assertion
amounts := col.(*gframe.Float64Column).Data() // []float64

// With the generic helper
amounts, err = gframe.Collect[float64](col)
```

## Export to JSON

`WriteSliceAsJSON` writes the rows from `start` (included) to `end` (excluded),
with one JSON object per line.

```go
err := df.WriteSliceAsJSON(os.Stdout, 0, df.NumRows())
// {"order_id":1,"customer_id":"alice","amount":12.5,"status":"paid"}
// ...
```

## Add a computed column

```go
col := gframe.Must(df.Column("amount"))

amounts, err := gframe.Collect[float64](col)
if err != nil {
	panic(err)
}

discounted := make([]float64, len(amounts))
for i, v := range amounts {
    discounted[i] = v * 0.9
}

df, err = df.AddColumn(gframe.Float64Col("discounted", discounted))
```

## Pipeline

`Pipeline` chains operations and handles errors once. After the first error, the
next steps are skipped and `Result` returns the error.

```go
res, err := df.Pipe().
    Filter(gframe.Col("status").Eq("paid")).
    Sort("amount", false).
    Head(10).
    Result()
```

For scripts, combine it with [`Must`](#handle-errors-with-must):

```go
res := gframe.Must(
    df.Pipe().
        Filter(gframe.Col("status").Eq("paid")).
        Result(),
)
```

The available steps are `Filter`, `Select`, `Sort`, `MultiSort`, `Rename`, `Head`,
`Row`, `Slice`, `Unique`, `DropNulls`, `Concat`, `Join`, `AddColumn` and
`GroupByAgg`.

`GroupByAgg` does `GroupBy` and `Agg` in a single step:

```go
res, err := df.Pipe().
    GroupByAgg(
        []string{"customer_id"},
        gframe.CountAgg("nb_orders"),
        gframe.SumAgg("amount", "total_amount"),
    ).
    Sort("total_amount", false).
    Result()
```

### Add a column inside a Pipeline

`AddColumn` takes a function that builds a column from the current DataFrame.
`ApplyCol` creates this function from an `Apply` call:

```go
res, err := df.Pipe().
    Filter(gframe.Col("status").Eq("paid")).
    AddColumn(gframe.ApplyCol("amount", "amount_with_tax", func(amount float64) (float64, error) {
        return amount * 1.2, nil
    })).
    Result()
```

Nulls and errors are handled as in [`Apply`](#apply-a-function-to-a-column).
You can also write the function yourself:

```go
res, err := df.Pipe().
    AddColumn(func(df *gframe.DataFrame) (gframe.Column, error) {
        return gframe.StringCol("source", make([]string, df.NumRows())), nil
    }).
    Result()
```

## Handle errors with Must

`Must` panics on error. It is useful for scripts and data exploration:

```go
df  := gframe.Must(parquet.Read("orders.parquet", 1_000_000))
top := gframe.Must(df.Sort("amount", false))
```

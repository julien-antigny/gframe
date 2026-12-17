package parquet_test

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"
	"github.com/julien-antigny/gframe/parquet"
)

const (
	benchRows      = 1_000_000
	benchRowGroups = 10
	// benchRecent keeps the last 10% of the orders, i.e. one row group.
	benchRecent = int64(benchRows - benchRows/benchRowGroups)
)

var benchResult *gframe.DataFrame

// writeOrders writes 1M orders with 8 columns in 10 row groups.
// Orders are sorted by order_id, like data appended over time.
func writeOrders(b *testing.B) string {
	b.Helper()

	path := filepath.Join(b.TempDir(), "orders.parquet")
	sink, err := parquet.NewSinkWriter(path)
	if err != nil {
		b.Fatal(err)
	}

	rng := rand.New(rand.NewPCG(1, 2))
	statuses := []string{"paid", "pending", "shipped", "cancelled"}
	countries := []string{"FR", "DE", "ES", "IT", "BE"}
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	n := benchRows / benchRowGroups
	for g := range benchRowGroups {
		id := make([]int64, n)
		customer := make([]string, n)
		status := make([]string, n)
		country := make([]string, n)
		amount := make([]float64, n)
		tax := make([]float64, n)
		quantity := make([]int64, n)
		createdAt := make([]time.Time, n)

		for i := range n {
			row := g*n + i
			id[i] = int64(row)
			customer[i] = fmt.Sprintf("customer-%04d", rng.IntN(1000))
			status[i] = statuses[rng.IntN(len(statuses))]
			country[i] = countries[rng.IntN(len(countries))]
			amount[i] = rng.Float64() * 500
			tax[i] = amount[i] * 0.2
			quantity[i] = int64(rng.IntN(10) + 1)
			createdAt[i] = start.Add(time.Duration(row) * time.Second)
		}

		chunk, err := gframe.New(
			gframe.Int64Col("order_id", id),
			gframe.StringCol("customer", customer),
			gframe.StringCol("status", status),
			gframe.StringCol("country", country),
			gframe.Float64Col("amount", amount),
			gframe.Float64Col("tax", tax),
			gframe.Int64Col("quantity", quantity),
			gframe.DateCol("created_at", createdAt),
		)
		if err != nil {
			b.Fatal(err)
		}
		if err := sink.WriteChunk(chunk); err != nil {
			b.Fatal(err)
		}
	}

	if err := sink.Close(); err != nil {
		b.Fatal(err)
	}

	return path
}

func runBench(
	b *testing.B, wantRows int, fn func() (*gframe.DataFrame, error),
) {
	b.Helper()
	b.ReportAllocs()

	for b.Loop() {
		df, err := fn()
		if err != nil {
			b.Fatal(err)
		}
		if df.NumRows() != wantRows {
			b.Fatalf("got %d rows, want %d", df.NumRows(), wantRows)
		}
		benchResult = df
	}
}

// BenchmarkTotalPerCustomer sums the paid orders of each customer.
func BenchmarkTotalPerCustomer(b *testing.B) {
	path := writeOrders(b)

	b.Run("eager", func(b *testing.B) {
		runBench(b, 1000, func() (*gframe.DataFrame, error) {
			df, err := parquet.Read(path, benchRows)
			if err != nil {
				return nil, err
			}

			return df.Pipe().
				Filter(gframe.Col("status").Equal("paid")).
				GroupByAgg(
					[]string{"customer"}, gframe.SumAgg("amount", "total"),
				).
				Result()
		})
	})

	b.Run("lazy", func(b *testing.B) {
		runBench(b, 1000, func() (*gframe.DataFrame, error) {
			return parquet.ScanParquet(path).
				Filter(lazy.Col("status").Eq("paid")).
				GroupBy("customer").
				Agg(gframe.SumAgg("amount", "total")).
				Collect()
		})
	})
}

// BenchmarkRecentOrders reads two columns of the last 10% of the orders.
func BenchmarkRecentOrders(b *testing.B) {
	path := writeOrders(b)
	want := benchRows/benchRowGroups - 1

	b.Run("eager", func(b *testing.B) {
		runBench(b, want, func() (*gframe.DataFrame, error) {
			df, err := parquet.Read(path, benchRows)
			if err != nil {
				return nil, err
			}

			return df.Pipe().
				Filter(gframe.Col("order_id").Gt(benchRecent)).
				Select("customer", "amount").
				Result()
		})
	})

	b.Run("lazy", func(b *testing.B) {
		runBench(b, want, func() (*gframe.DataFrame, error) {
			return parquet.ScanParquet(path).
				Filter(lazy.Col("order_id").Gt(benchRecent)).
				Select("customer", "amount").
				Collect()
		})
	})
}

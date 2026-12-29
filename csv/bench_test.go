package csv

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"
)

const benchRows = 1_000_000

var benchResult *gframe.DataFrame

// writeOrders writes 1M orders with 8 columns, like the Parquet benchmarks.
func writeOrders(b *testing.B) string {
	b.Helper()

	rng := rand.New(rand.NewPCG(1, 2))
	statuses := []string{"paid", "pending", "shipped", "cancelled"}
	countries := []string{"FR", "DE", "ES", "IT", "BE"}
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	var sb strings.Builder
	sb.WriteString("order_id,customer,status,country,amount,tax,quantity," +
		"created_at\n")
	for i := range benchRows {
		amount := rng.Float64() * 500
		fmt.Fprintf(
			&sb, "%d,customer-%04d,%s,%s,%.2f,%.2f,%d,%s\n",
			i, rng.IntN(1000),
			statuses[rng.IntN(len(statuses))],
			countries[rng.IntN(len(countries))],
			amount, amount*0.2, rng.IntN(10)+1,
			start.AddDate(0, 0, i/3000).Format(time.DateOnly),
		)
	}

	path := filepath.Join(b.TempDir(), "orders.csv")
	if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
		b.Fatal(err)
	}
	return path
}

// BenchmarkRead reads 1M rows on 1, 2, 4 and 8 cores.
func BenchmarkRead(b *testing.B) {
	path := writeOrders(b)

	for _, workers := range []int{1, 2, 4, 8} {
		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f, err := os.Open(path)
				if err != nil {
					b.Fatal(err)
				}
				df, err := readFrom(f, blockSize, workers, nil)
				_ = f.Close()
				if err != nil {
					b.Fatal(err)
				}
				if df.NumRows() != benchRows {
					b.Fatalf("got %d rows, want %d", df.NumRows(), benchRows)
				}
				benchResult = df
			}
		})
	}
}

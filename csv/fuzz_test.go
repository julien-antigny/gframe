package csv

import (
	"strings"
	"testing"

	"github.com/julien-antigny/gframe"
)

// FuzzReadFrom checks that reading never panics, and that the block
// size does not change the result.
//
// Run it with: go test -fuzz=FuzzReadFrom ./csv
func FuzzReadFrom(f *testing.F) {
	// Starting files. The fuzzer changes them to make new ones.
	f.Add("id,name,score\n1,bob,1.5\n2,,\n3,eve,3.5\n") // types and nulls
	f.Add("")                                           // empty file
	f.Add("a,b\n")                                      // header only
	f.Add(",a\n0,x\n1,y\n")                             // empty column name
	f.Add("id,name\n1,\"a\nb\"\n2,\"x,y\"\n")           // quoted fields
	f.Add("a,b\r\n1,\"x\"\"y\"\r\n2,3\r\n")             // \r\n and ""
	f.Add("a\n1\n\n3\n")                                // empty line
	f.Add("a,b\n1,2,3\n")                               // wrong field count
	f.Add("\n0")                                        // empty line first

	f.Fuzz(func(t *testing.T, input string) {
		// Step 1: Reading input with one block:
		want, err := readFrom(strings.NewReader(input), 1<<20, 1, nil)
		if err != nil {
			return
		}

		// Step 2: The type of each column is guessed from the first block only.
		// Force every column to string, so that all block sizes agree.
		o := &Options{Types: allStrings(want)}
		want, err = readFrom(strings.NewReader(input), 1<<20, 1, o)
		if err != nil {
			t.Fatalf("one block, all strings: %v", err)
		}

		// Step 3 - Reading with few blocks
		for _, size := range []int{1, 7, 64} {
			got, err := readFrom(strings.NewReader(input), size, 3, o)
			if err != nil {
				t.Fatalf("size=%d: %v", size, err)
			}
			if !want.Equal(got) {
				t.Fatalf(
					"size=%d:\nexpected:\n%v\ngot:\n%v", size, want, got,
				)
			}
		}
	})
}

// allStrings returns a string type for each column of df.
func allStrings(df *gframe.DataFrame) map[string]gframe.DType {
	types := make(map[string]gframe.DType, df.NumColumns())
	for _, name := range df.Columns() {
		types[name] = gframe.String
	}
	return types
}

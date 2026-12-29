package csv

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/julien-antigny/gframe"
)

const blockSize = 1 << 20 // 1 MiB

// Read reads the CSV file at path. See ReadFrom.
func Read(path string, opts *Options) (*gframe.DataFrame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	return ReadFrom(f, opts)
}

// ReadFrom reads a CSV file from r. The first line holds the column names.
// The type of each column is guessed from the first rows, and an empty
// cell is null. The blocks of the file are read on all cores.
// opts changes these defaults; it may be nil.
func ReadFrom(r io.Reader, opts *Options) (*gframe.DataFrame, error) {
	df, err := readFrom(r, blockSize, runtime.GOMAXPROCS(0), opts)
	if err != nil {
		return nil, fmt.Errorf("csv: %w", err)
	}
	return df, nil
}

// result is the DataFrame of one block, or the error found in it.
type result struct {
	df  *gframe.DataFrame
	err error
}

// readFrom reads r in blocks of about size bytes, with at most workers
// blocks read at the same time.
func readFrom(
	r io.Reader, size, workers int, opts *Options,
) (*gframe.DataFrame, error) {
	var o Options
	if opts != nil {
		o = *opts
	}

	sp := newSplitter(r, size)
	f := newFormat(o)

	names, first, line, err := readNames(sp, f, o.NoHeader)
	if errors.Is(err, io.EOF) {
		return gframe.New()
	}
	if err != nil {
		return nil, err
	}

	names, err = cleanNames(names)
	if err != nil {
		return nil, err
	}

	s, err := inferSchema(names, first, f)
	if err != nil {
		return nil, shiftLines(err, line-1)
	}

	s, err = s.withTypes(o.Types)
	if err != nil {
		return nil, err
	}

	// One result channel per block, in file order. When workers blocks
	// are in progress, the splitter waits.
	results := make(chan chan result, workers)
	stop := make(chan struct{})
	go readBlocks(sp, first, line, s, f, results, stop)

	var dfs []*gframe.DataFrame
	for ch := range results {
		res := <-ch
		if res.err != nil {
			close(stop)
			return nil, res.err
		}
		dfs = append(dfs, res.df)
	}
	return gframe.Concat(dfs...)
}

// readNames reads the first blocks of sp to get the column names: from
// the header, or column_1, column_2, ... if noHeader is true. It returns
// the names, the first block of data, and the line where this block
// starts in the file. A file without any line gives io.EOF.
func readNames(
	sp *splitter, f format, noHeader bool,
) ([]string, block, int, error) {
	line := 1
	for {
		b, err := sp.next()
		if err != nil {
			return nil, nil, 0, err
		}

		var names []string
		data := b
		if noHeader {
			names, err = defaultNames(b, f)
		} else {
			var headerLines int
			names, data, headerLines, err = readHeader(b, f)
			line += headerLines
		}

		// The block holds only empty lines: try the next one.
		if errors.Is(err, io.EOF) {
			line += countLines(b)
			continue
		}
		if err != nil {
			return nil, nil, 0, err
		}
		return names, data, line, nil
	}
}

// readBlocks converts first, which starts on line firstLine of the file,
// then each next block of sp, each in its own goroutine. It sends one
// result channel per block to results, in file order. It stops at the
// end of the file, after a read error, or when stop is closed.
func readBlocks(
	sp *splitter, first block, firstLine int, s schema, f format,
	results chan<- chan result, stop <-chan struct{},
) {
	defer close(results)

	// line is the line number of b in the file.
	b, line := first, firstLine
	for {
		ch := make(chan result, 1)
		select {
		case results <- ch:
		case <-stop:
			return
		}

		go func(b block, line int) {
			df, err := b.toDataFrame(s, f, line)
			ch <- result{df: df, err: err}
		}(b, line)
		line += countLines(b)

		next, err := sp.next()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			ch := make(chan result, 1)
			ch <- result{err: err}
			select {
			case results <- ch:
			case <-stop:
			}
			return
		}
		b = next
	}
}

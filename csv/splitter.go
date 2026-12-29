package csv

import (
	"bytes"
	"errors"
	"io"
	"slices"
)

// splitter cuts a CSV file into blocks of about size bytes.
type splitter struct {
	r     io.Reader
	size  int
	extra []byte // bytes read after the last cut, kept for the next block
}

func newSplitter(r io.Reader, size int) *splitter {
	return &splitter{
		r:    r,
		size: size,
	}
}

// next returns the next block, or io.EOF at the end of the file.
// A line longer than size makes the block grow. The last block holds
// all that is left, even without a final line end.
func (s *splitter) next() (block, error) {
	// Start the block with the extra bytes of the previous call.
	// The buffer has room for at least as many new bytes.
	buf := make([]byte, 0, max(s.size, 2*len(s.extra)))
	buf = append(buf, s.extra...)
	s.extra = nil

	for {
		// Fill the buffer.
		n, err := io.ReadFull(s.r, buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]

		// End of the file: the last block is all that is left.
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				if len(buf) == 0 {
					return nil, io.EOF
				}
				return buf, nil
			}

			return nil, err
		}

		// Cut after the last full line, and keep the rest for later.
		if end := lastLineEnd(buf); end != -1 {
			s.extra = buf[end:]
			return buf[:end], nil
		}

		// No full line yet: double the buffer and read more.
		buf = slices.Grow(buf, len(buf))
	}
}

// lastLineEnd returns the index just after the last line end of buf,
// or -1 if there is none. It skips line ends inside quotes.
func lastLineEnd(buf []byte) int {
	end := len(buf)
	for {
		i := bytes.LastIndexByte(buf[:end], '\n')
		if i < 0 {
			return -1
		}
		// The line end is outside quotes if an even number of quotes
		// comes before it. An escaped quote ("") counts twice.
		if bytes.Count(buf[:i], []byte{'"'})%2 == 0 {
			return i + 1
		}
		end = i
	}
}

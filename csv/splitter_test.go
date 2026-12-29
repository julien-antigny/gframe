package csv

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type splitterSuite struct {
	suite.Suite
}

func (s *splitterSuite) TestLastLineEnd() {
	tests := []struct {
		name string
		buf  string
		want int
	}{
		{
			"no line end",
			"a,b",
			-1,
		},
		{
			"one line",
			"a,b\n",
			4,
		},
		{
			"cut after the last full line",
			"a,b\nc,d\ne,",
			8,
		},
		{
			"line end inside quotes",
			"a,\"b\nc\"\nd",
			8,
		},
		{
			"only a quoted line end",
			"a,\"b\nc",
			-1,
		},
		{
			"escaped quote",
			"a,\"b\"\"\nc\"\nd",
			10,
		},
		{
			"windows line end",
			"a,b\r\nc",
			5,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, lastLineEnd([]byte(tt.buf)))
		})
	}
}

func (s *splitterSuite) TestNext() {
	tests := []struct {
		name  string
		input string
		size  int
		want  []string
	}{
		{
			"short input",
			"a,b\n1,2\n",
			100,
			[]string{"a,b\n1,2\n"},
		},
		{
			"no final line end",
			"a,b\n1,2",
			100,
			[]string{"a,b\n1,2"},
		},
		{
			"cut after each full line",
			"a,b\n1,2\n3,4\n",
			6,
			[]string{"a,b\n", "1,2\n", "3,4\n"},
		},
		{
			"line longer than size",
			"abcdef,g\n1,2\n3,4\n5,6\n",
			4,
			[]string{"abcdef,g\n1,2\n", "3,4\n", "5,6\n"},
		},
		{
			"quoted line end",
			"a,\"b\nc\"\n1,2\n",
			4,
			[]string{"a,\"b\nc\"\n", "1,2\n"},
		},
		{
			"empty input",
			"",
			100,
			nil,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			sp := newSplitter(strings.NewReader(tt.input), tt.size)

			var got []string
			for {
				b, err := sp.next()
				if errors.Is(err, io.EOF) {
					break
				}
				s.Require().NoError(err)
				got = append(got, string(b))
			}
			s.Equal(tt.want, got)
		})
	}
}

func TestSplitter(t *testing.T) {
	suite.Run(t, &splitterSuite{})
}

package csv

import (
	"io"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type schemaSuite struct {
	suite.Suite
}

func (s *schemaSuite) TestReadHeader() {
	tests := []struct {
		name      string
		block     string
		wantNames []string
		wantRest  string
		wantLines int
	}{
		{
			"header and rows",
			"id,name\n1,bob\n",
			[]string{"id", "name"},
			"1,bob\n",
			1,
		},
		{"header only", "id,name\n", []string{"id", "name"}, "", 1},
		{"no final line end", "id,name", []string{"id", "name"}, "", 1},
		{
			"quoted name with a line end",
			"\"first\nname\",id\nbob,1\n",
			[]string{"first\nname", "id"},
			"bob,1\n",
			2,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			names, rest, lines, err := readHeader(block(tt.block), comma)
			s.Require().NoError(err)
			s.Equal(tt.wantNames, names)
			s.Equal(tt.wantRest, string(rest))
			s.Equal(tt.wantLines, lines)
		})
	}
}

func (s *schemaSuite) TestReadHeader_EmptyBlock() {
	_, _, _, err := readHeader(block(""), comma)
	s.Require().ErrorIs(err, io.EOF)
}

func (s *schemaSuite) TestDefaultNames() {
	names, err := defaultNames(block("1,bob,2.5\n2,ann,3\n"), comma)
	s.Require().NoError(err)
	s.Equal([]string{"column_1", "column_2", "column_3"}, names)
}

func (s *schemaSuite) TestDefaultNames_EmptyBlock() {
	_, err := defaultNames(block(""), comma)
	s.Require().ErrorIs(err, io.EOF)
}

func (s *schemaSuite) TestCleanNames() {
	tests := []struct {
		name  string
		names []string
		want  []string
	}{
		{"good names", []string{"a", "b"}, []string{"a", "b"}},
		{
			"empty names get their position",
			[]string{"", "a", ""},
			[]string{"column_1", "a", "column_3"},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			got, err := cleanNames(tt.names)
			s.Require().NoError(err)
			s.Equal(tt.want, got)
		})
	}
}

func (s *schemaSuite) TestCleanNames_Twice() {
	tests := []struct {
		name    string
		names   []string
		wantErr string
	}{
		{
			"same name",
			[]string{"a", "b", "a"},
			`header: column "a" appears twice`,
		},
		{
			"empty name gives an existing name",
			[]string{"column_2", ""},
			`header: column "column_2" appears twice`,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			_, err := cleanNames(tt.names)
			s.Require().EqualError(err, tt.wantErr)
		})
	}
}

func (s *schemaSuite) TestInferSchema() {
	tests := []struct {
		name  string
		names []string
		block string
		want  schema
	}{
		{
			"one type per column",
			[]string{"id", "name", "price"},
			"1,bob,2.5\n2,ann,3\n",
			schema{
				{"id", gframe.Int64},
				{"name", gframe.String},
				{"price", gframe.Float64},
			},
		},
		{
			"nulls do not count",
			[]string{"id", "x"},
			",a\n3,b\n",
			schema{{"id", gframe.Int64}, {"x", gframe.String}},
		},
		{
			"no rows",
			[]string{"a", "b"},
			"",
			schema{{"a", gframe.String}, {"b", gframe.String}},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			got, err := inferSchema(tt.names, block(tt.block), comma)
			s.Require().NoError(err)
			s.Equal(tt.want, got)
		})
	}
}

func (s *schemaSuite) TestInferSchema_WrongFieldCount() {
	_, err := inferSchema([]string{"a", "b"}, block("1,2,3\n"), comma)
	s.Require().Error(err)
}

func (s *schemaSuite) TestInferSchema_NullValues() {
	got, err := inferSchema(
		[]string{"id"},
		block("1\nNA\n3\n"),
		format{sep: ',', nulls: []string{"NA"}},
	)
	s.Require().NoError(err)
	s.Equal(schema{{"id", gframe.Int64}}, got)
}

func (s *schemaSuite) TestWithTypes() {
	inferred := schema{{"id", gframe.Int64}, {"code", gframe.Int64}}

	got, err := inferred.withTypes(map[string]gframe.DType{
		"code": gframe.String,
	})
	s.Require().NoError(err)

	want := schema{{"id", gframe.Int64}, {"code", gframe.String}}
	s.Equal(want, got)
	// The inferred schema does not change.
	s.Equal(gframe.Int64, inferred[1].dtype)
}

func (s *schemaSuite) TestWithTypes_NoTypes() {
	inferred := schema{{"id", gframe.Int64}}

	got, err := inferred.withTypes(nil)
	s.Require().NoError(err)
	s.Equal(inferred, got)
}

func (s *schemaSuite) TestWithTypes_UnknownColumn() {
	inferred := schema{{"id", gframe.Int64}}

	_, err := inferred.withTypes(map[string]gframe.DType{
		"ID": gframe.String,
	})
	s.Require().EqualError(err, `types: no column "ID" in the file`)
}

func (s *schemaSuite) TestWithTypes_UnsupportedType() {
	inferred := schema{{"id", gframe.Int64}}

	_, err := inferred.withTypes(map[string]gframe.DType{
		"id": gframe.ListInt64,
	})
	s.Require().ErrorContains(err, `types: column "id": unsupported`)
}

func TestSchema(t *testing.T) {
	suite.Run(t, &schemaSuite{})
}

package csv

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type schemaSuite struct {
	suite.Suite
}

func (s *schemaSuite) TestInferSchema() {
	tests := []struct {
		name  string
		block string
		want  schema
	}{
		{
			"one type per column",
			"id,name,price\n1,bob,2.5\n2,ann,3\n",
			schema{
				{"id", gframe.Int64},
				{"name", gframe.String},
				{"price", gframe.Float64},
			},
		},
		{
			"nulls do not count",
			"id,x\n,a\n3,b\n",
			schema{{"id", gframe.Int64}, {"x", gframe.String}},
		},
		{
			"header only",
			"a,b\n",
			schema{{"a", gframe.String}, {"b", gframe.String}},
		},
		{"empty block", "", nil},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			got, err := inferSchema(block(tt.block), comma)
			s.Require().NoError(err)
			s.Equal(tt.want, got)
		})
	}
}

func (s *schemaSuite) TestInferSchema_WrongFieldCount() {
	_, err := inferSchema(block("a,b\n1,2,3\n"), comma)
	s.Require().Error(err)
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

func (s *schemaSuite) TestInferSchema_NullValues() {
	got, err := inferSchema(
		block("id\n1\nNA\n3\n"), format{sep: ',', nulls: []string{"NA"}},
	)
	s.Require().NoError(err)
	s.Equal(schema{{"id", gframe.Int64}}, got)
}

func TestSchema(t *testing.T) {
	suite.Run(t, &schemaSuite{})
}

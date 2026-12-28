package spec_test

// Spec: Join
//
// Join puts side by side the rows of two tables that have the same key.
// The lazy API has no Join yet, so the specs check the classic and
// pipeline APIs.
//
// R1. A row matches every row of the other table with an equal key.
// R2. Rows follow the order of the left table. The matches of one row
//     follow the order of the right table.
// R3. Left, right and full joins also keep the rows without a match on
//     their side. The columns of the other table are null in these rows.
//     Right rows without a match come last, in their order.
// R4. A null key matches no row, not even a row with a null key.
// R5. The key column of the result keeps the key of each row, even null.
// R6. The other columns keep their values, even null.

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/spec/internal"
	"github.com/stretchr/testify/suite"
)

type joinSuite struct {
	internal.Suite
}

func (s *joinSuite) Test_R1_R2_InnerJoinMatchesEveryEqualKey() {
	orders := s.FromRows(
		[]string{"customer_id:int64", "amount:int64"},
		[]any{2, 10},
		[]any{1, 20},
		[]any{3, 30},
	)

	customers := s.FromRows(
		[]string{"customer_id:int64", "name:string"},
		[]any{1, "Ann"},
		[]any{2, "Bob"},
		[]any{1, "Ann bis"},
	)

	expected := s.FromRows(
		[]string{"customer_id:int64", "amount:int64", "name:string"},
		[]any{2, 10, "Bob"},
		[]any{1, 20, "Ann"},
		[]any{1, 20, "Ann bis"},
	)

	classic, err := orders.
		Join(customers, "customer_id", gframe.InnerJoin)
	s.Require().NoError(err)

	pipeline, err := orders.
		Pipe().
		Join(customers, "customer_id", gframe.InnerJoin).
		Result()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
}

func (s *joinSuite) Test_R3_FullJoinKeepsRowsWithoutMatch() {
	orders := s.FromRows(
		[]string{"customer_id:int64", "amount:int64"},
		[]any{1, 10},
		[]any{3, 30},
	)

	customers := s.FromRows(
		[]string{"customer_id:int64", "name:string"},
		[]any{4, "Dan"},
		[]any{1, "Ann"},
	)

	expected := s.FromRows(
		[]string{"customer_id:int64", "amount:int64", "name:string"},
		[]any{1, 10, "Ann"},
		[]any{3, 30, nil},
		[]any{4, nil, "Dan"},
	)

	classic, err := orders.
		Join(customers, "customer_id", gframe.FullOuter)
	s.Require().NoError(err)

	pipeline, err := orders.
		Pipe().
		Join(customers, "customer_id", gframe.FullOuter).
		Result()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
}

func (s *joinSuite) Test_R4_NullKeyMatchesNoRow() {
	orders := s.FromRows(
		[]string{"customer_id:int64", "amount:int64"},
		[]any{0, 10},
		[]any{nil, 30},
	)

	customers := s.FromRows(
		[]string{"customer_id:int64", "name:string"},
		[]any{0, "Zoe"},
		[]any{nil, "Unknown"},
	)

	expected := s.FromRows(
		[]string{"customer_id:int64", "amount:int64", "name:string"},
		[]any{0, 10, "Zoe"},
	)

	classic, err := orders.
		Join(customers, "customer_id", gframe.InnerJoin)
	s.Require().NoError(err)

	pipeline, err := orders.
		Pipe().
		Join(customers, "customer_id", gframe.InnerJoin).
		Result()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
}

func (s *joinSuite) Test_R3_R4_R5_FullJoinKeepsNullKeys() {
	orders := s.FromRows(
		[]string{"customer_id:int64", "amount:int64"},
		[]any{0, 10},
		[]any{nil, 30},
	)

	customers := s.FromRows(
		[]string{"customer_id:int64", "name:string"},
		[]any{0, "Zoe"},
		[]any{nil, "Unknown"},
	)

	expected := s.FromRows(
		[]string{"customer_id:int64", "amount:int64", "name:string"},
		[]any{0, 10, "Zoe"},
		[]any{nil, 30, nil},
		[]any{nil, nil, "Unknown"},
	)

	classic, err := orders.
		Join(customers, "customer_id", gframe.FullOuter)
	s.Require().NoError(err)

	pipeline, err := orders.
		Pipe().
		Join(customers, "customer_id", gframe.FullOuter).
		Result()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
}

func (s *joinSuite) Test_R6_OtherColumnsKeepTheirNulls() {
	orders := s.FromRows(
		[]string{"customer_id:int64", "amount:int64"},
		[]any{1, nil},
		[]any{2, 20},
	)

	customers := s.FromRows(
		[]string{"customer_id:int64", "name:string"},
		[]any{1, "Ann"},
		[]any{2, nil},
	)

	expected := s.FromRows(
		[]string{"customer_id:int64", "amount:int64", "name:string"},
		[]any{1, nil, "Ann"},
		[]any{2, 20, nil},
	)

	classic, err := orders.
		Join(customers, "customer_id", gframe.InnerJoin)
	s.Require().NoError(err)

	pipeline, err := orders.
		Pipe().
		Join(customers, "customer_id", gframe.InnerJoin).
		Result()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
}

func TestJoin(t *testing.T) {
	suite.Run(t, new(joinSuite))
}

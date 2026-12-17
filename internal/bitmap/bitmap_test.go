package bitmap

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type bitmapSuite struct {
	suite.Suite
}

func (suite *bitmapSuite) TestNew_AllZero() {
	b := New(100)
	for i := range 100 {
		suite.False(b.IsSet(i), "bit %d should be 0", i)
	}
}

func (suite *bitmapSuite) TestFull_AllSet() {
	b := Full(100)
	for i := range 100 {
		suite.True(b.IsSet(i), "bit %d should be 1", i)
	}
}

func (suite *bitmapSuite) TestFull_NoPaddingBits() {
	b := Full(65)
	suite.Equal(65, b.Count())
}

func (suite *bitmapSuite) TestFull_ExactWordBoundary() {
	b := Full(64)
	suite.Equal(64, b.Count())
}

func (suite *bitmapSuite) TestSet_IsSet() {
	b := New(200)
	b.Set(0)
	b.Set(63)
	b.Set(64)
	b.Set(127)
	b.Set(199)

	suite.True(b.IsSet(0))
	suite.True(b.IsSet(63))
	suite.True(b.IsSet(64))
	suite.True(b.IsSet(127))
	suite.True(b.IsSet(199))

	suite.False(b.IsSet(1))
	suite.False(b.IsSet(65))
	suite.False(b.IsSet(100))
}

func (suite *bitmapSuite) TestClear_OnFull() {
	b := Full(200)
	b.Clear(0)
	b.Clear(63)
	b.Clear(64)
	b.Clear(127)
	b.Clear(199)

	suite.False(b.IsSet(0))
	suite.False(b.IsSet(63))
	suite.False(b.IsSet(64))
	suite.False(b.IsSet(127))
	suite.False(b.IsSet(199))

	// Untouched bits in the same words as a cleared bit must survive.
	suite.True(b.IsSet(1))
	suite.True(b.IsSet(62))
	suite.True(b.IsSet(65))
	suite.True(b.IsSet(126))
	suite.True(b.IsSet(198))
}

func (suite *bitmapSuite) TestClear_IsIdempotent() {
	b := Full(8)
	b.Clear(3)
	b.Clear(3)
	suite.False(b.IsSet(3))
	suite.Equal(7, b.Count())
}

func (suite *bitmapSuite) TestClear_ThenSet_Restores() {
	b := Full(8)
	b.Clear(3)
	b.Set(3)
	suite.True(b.IsSet(3))
	suite.Equal(8, b.Count())
}

func (suite *bitmapSuite) TestCount() {
	b := New(100)
	suite.Equal(0, b.Count())

	b.Set(0)
	b.Set(50)
	b.Set(99)
	suite.Equal(3, b.Count())
}

func (suite *bitmapSuite) TestAnd() {
	a := New(8)
	a.Set(0)
	a.Set(1)
	a.Set(2)

	b := New(8)
	b.Set(1)
	b.Set(2)

	got := a.And(b)

	suite.False(got.IsSet(0))
	suite.True(got.IsSet(1))
	suite.True(got.IsSet(2))
	suite.Equal(2, got.Count())
}

func (suite *bitmapSuite) TestOr() {
	a := New(8)
	a.Set(0)
	a.Set(1)

	b := New(8)
	b.Set(1)
	b.Set(2)

	got := a.Or(b)
	suite.True(got.IsSet(0))
	suite.True(got.IsSet(1))
	suite.True(got.IsSet(2))
	suite.Equal(3, got.Count())
}

func (suite *bitmapSuite) TestNot() {
	b := New(4)
	b.Set(0)
	b.Set(2)

	got := b.Not()
	suite.False(got.IsSet(0))
	suite.True(got.IsSet(1))
	suite.False(got.IsSet(2))
	suite.Equal(2, got.Count())
}

func (suite *bitmapSuite) TestNot_NoPaddingBits() {
	b := New(65)
	got := b.Not()
	suite.Equal(65, got.Count())
}

func (suite *bitmapSuite) TestNot_Full_IsEmpty() {
	got := Full(100).Not()
	suite.Equal(0, got.Count())
}

func (suite *bitmapSuite) TestAnd_WithFull() {
	b := New(50)
	b.Set(10)
	b.Set(20)

	got := b.And(Full(50))
	suite.Equal(2, got.Count())
	suite.True(got.IsSet(10))
	suite.True(got.IsSet(20))
}

func (suite *bitmapSuite) TestOr_WithEmpty() {
	b := New(50)
	b.Set(10)

	got := b.Or(New(50))
	suite.Equal(1, got.Count())
	suite.True(got.IsSet(10))
}

func TestBitMap(t *testing.T) {
	suite.Run(t, &bitmapSuite{})
}

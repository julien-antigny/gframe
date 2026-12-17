package parquet

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/suite"
)

type stringInternSuite struct {
	suite.Suite
}

func (suite *stringInternSuite) TestGet_FirstValue() {
	s := newStringIntern()
	suite.Equal("hello", s.get([]byte("hello")))
}

func (suite *stringInternSuite) TestGet_ConsecutiveRepeat_SharesUnderlyingData() {
	s := newStringIntern()
	first := s.get([]byte("hello"))
	// This []byte has the same content but a different backing array.
	// Only interning can return the same underlying string data.
	second := s.get([]byte("hello"))

	suite.Equal(first, second)
	suite.True(
		unsafe.StringData(first) == unsafe.StringData(second),
		"repeated identical values must share the same underlying data, not just compare equal",
	)
}

func (suite *stringInternSuite) TestGet_NonConsecutiveRepeat_StillSharesUnderlyingData() {
	s := newStringIntern()
	a1 := s.get([]byte("a"))
	_ = s.get([]byte("b"))
	a2 := s.get([]byte("a")) // not consecutive, so it must use the map and not the fast path

	suite.Equal(a1, a2)
	suite.True(unsafe.StringData(a1) == unsafe.StringData(a2))
}

func (suite *stringInternSuite) TestGet_DifferentValues_NotConfused() {
	s := newStringIntern()
	suite.Equal("hello", s.get([]byte("hello")))
	suite.Equal("world", s.get([]byte("world")))
}

// TestGet_EmptyStringDoesNotDisableFastPath guards the hasLast/last split:
// an implementation using last == "" as the "no previous value" sentinel
// would incorrectly treat a genuinely empty string value as "no fast path
// available yet" forever.
func (suite *stringInternSuite) TestGet_EmptyStringDoesNotDisableFastPath() {
	s := newStringIntern()
	suite.Equal("", s.get([]byte("")))
	suite.True(s.hasLast)
	suite.Equal("", s.get([]byte("")))
	suite.Equal("x", s.get([]byte("x")))
}

func (suite *stringInternSuite) TestGet_StopsInterningPastMaxSize() {
	s := newStringIntern()
	for i := range stringInternMaxSize {
		s.get(fmt.Appendf(nil, "v%d", i))
	}
	suite.NotNil(s.m, "must still be interning at exactly the cap")

	v := s.get([]byte("overflow"))
	suite.Equal("overflow", v)
	suite.Nil(s.m, "interning must stop once the cap is exceeded")
	suite.False(s.hasLast)

	// After the cap, values are returned without being cached,
	// even those seen before.
	suite.Equal("overflow", s.get([]byte("overflow")))
	suite.Equal("v0", s.get([]byte("v0")))
}

func (suite *stringInternSuite) TestGet_DisabledFromStart_ReturnsValueWithoutCaching() {
	s := &stringIntern{} // m is nil, so interning is disabled
	suite.Equal("hello", s.get([]byte("hello")))
	suite.False(s.hasLast)
}

func TestStringIntern(t *testing.T) {
	suite.Run(t, new(stringInternSuite))
}

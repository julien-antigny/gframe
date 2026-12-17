package gframe

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type structSuite struct {
	suite.Suite
}

func (suite *structSuite) TestFromStructList() {
	suite.Run("ok", func() {
		type User struct {
			Name          string
			IsSubscriber  bool
			Age           int64
			LoyaltyPoints float64
			Weight        float32
			SignupDate    time.Time
			Tags          []int64
			Scores        []float64
			Ratios        []float32
			Nicknames     []string
			Flags         []bool
			VisitDates    []time.Time
		}

		signupBob := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
		signupAlice := time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)
		visitBob := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
		visitAlice := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)

		users := []User{
			{
				Name:          "Bob",
				IsSubscriber:  true,
				Age:           18,
				LoyaltyPoints: 32.8,
				Weight:        80.5,
				SignupDate:    signupBob,
				Tags:          []int64{1, 2},
				Scores:        []float64{9.5, 8.0},
				Ratios:        []float32{0.1},
				Nicknames:     []string{"Bobby"},
				Flags:         []bool{true, false},
				VisitDates:    []time.Time{visitBob},
			},
			{
				Name:          "Alice",
				IsSubscriber:  false,
				Age:           36,
				LoyaltyPoints: 0.0,
				Weight:        62.25,
				SignupDate:    signupAlice,
				Tags:          []int64{3},
				Scores:        []float64{7.25},
				Ratios:        []float32{0.2, 0.3},
				Nicknames:     []string{"Al", "Ally"},
				Flags:         []bool{false},
				VisitDates:    []time.Time{visitAlice, visitBob},
			},
		}

		df, err := FromStructList(users)
		suite.Require().NoError(err)

		suite.Require().Equal(2, df.NumRows())

		colName, err := df.GetColumn("Name")
		suite.Require().NoError(err)
		suite.Equal([]string{"Bob", "Alice"}, colName.(*StringColumn).Data())

		isSubscriberCol, err := df.GetColumn("IsSubscriber")
		suite.Require().NoError(err)
		suite.Equal([]bool{true, false}, isSubscriberCol.(*BoolColumn).Data())

		ageCol, err := df.GetColumn("Age")
		suite.Require().NoError(err)
		suite.Equal(ageCol.(*Int64Column).Data(), []int64{18, 36})

		loyaltyPointsCol, err := df.GetColumn("LoyaltyPoints")
		suite.Require().NoError(err)
		suite.Equal(
			loyaltyPointsCol.(*Float64Column).Data(), []float64{32.8, 0.0},
		)

		weightCol, err := df.GetColumn("Weight")
		suite.Require().NoError(err)
		suite.Equal(
			[]float32{80.5, 62.25},
			weightCol.(*Float32Column).Data(),
		)

		signupDateCol, err := df.GetColumn("SignupDate")
		suite.Require().NoError(err)
		suite.Equal(
			[]time.Time{signupBob, signupAlice},
			signupDateCol.(*DateColumn).Data(),
		)

		tagsCol, err := df.GetColumn("Tags")
		suite.Require().NoError(err)
		suite.Equal(
			[][]int64{{1, 2}, {3}},
			tagsCol.(*ListInt64Column).Data(),
		)

		scoresCol, err := df.GetColumn("Scores")
		suite.Require().NoError(err)
		suite.Equal(
			[][]float64{{9.5, 8.0}, {7.25}},
			scoresCol.(*ListFloat64Column).Data(),
		)

		ratiosCol, err := df.GetColumn("Ratios")
		suite.Require().NoError(err)
		suite.Equal(
			[][]float32{{0.1}, {0.2, 0.3}},
			ratiosCol.(*ListFloat32Column).Data(),
		)

		nicknamesCol, err := df.GetColumn("Nicknames")
		suite.Require().NoError(err)
		suite.Equal(
			[][]string{{"Bobby"}, {"Al", "Ally"}},
			nicknamesCol.(*ListStringColumn).Data(),
		)

		flagsCol, err := df.GetColumn("Flags")
		suite.Require().NoError(err)
		suite.Equal(
			[][]bool{{true, false}, {false}},
			flagsCol.(*ListBoolColumn).Data(),
		)

		visitDatesCol, err := df.GetColumn("VisitDates")
		suite.Require().NoError(err)
		suite.Equal(
			[][]time.Time{{visitBob}, {visitAlice, visitBob}},
			visitDatesCol.(*ListDateColumn).Data(),
		)
	})

	suite.Run("unsupported list element type", func() {
		type User struct {
			Name string
			Tags []int
		}

		users := []User{{Name: "Bob", Tags: []int{1, 2}}}

		df, err := FromStructList(users)

		suite.Nil(df)
		suite.Require().Error(err)
		suite.EqualError(err, `unsupported field "Tags" of type []int`)
	})

	suite.Run("empty list", func() {
		type User struct {
			Name string
		}

		df, err := FromStructList([]User{})

		suite.Require().NoError(err)
		suite.Require().NotNil(df)
		suite.Equal(0, df.NumRows())
	})

	suite.Run("not a struct", func() {
		values := []string{"Bob", "Alice"}

		df, err := FromStructList(values)

		suite.Nil(df)
		suite.Require().Error(err)
		suite.EqualError(err, "expected struct, got string")
	})

	suite.Run("unsupported field type", func() {
		type User struct {
			Name string
			Age  int
		}

		users := []User{{Name: "Bob", Age: 18}}

		df, err := FromStructList(users)

		suite.Nil(df)
		suite.Require().Error(err)
		suite.EqualError(err, `unsupported field "Age" of type int`)
	})

	suite.Run("ignore unexported fields", func() {
		type User struct {
			Name string
			age  int64
		}

		users := []User{
			{Name: "Bob", age: 18},
			{Name: "Alice", age: 36},
		}

		df, err := FromStructList(users)

		suite.Require().NoError(err)
		suite.Require().Equal(2, df.NumRows())

		nameCol, err := df.GetColumn("Name")
		suite.Require().NoError(err)
		suite.Equal(
			[]string{"Bob", "Alice"}, nameCol.(*StringColumn).Data(),
		)

		_, err = df.GetColumn("age")
		suite.Require().Error(err)
	})

	suite.Run("named int64 type", func() {
		type UserID int64

		type User struct {
			ID   UserID
			Name string
		}

		users := []User{
			{ID: UserID(1), Name: "Bob"},
			{ID: UserID(2), Name: "Alice"},
		}

		df, err := FromStructList(users)

		suite.Require().NoError(err)
		suite.Require().Equal(2, df.NumRows())

		idCol, err := df.GetColumn("ID")
		suite.Require().NoError(err)
		suite.Equal(
			[]int64{1, 2}, idCol.(*Int64Column).Data(),
		)
	})

	suite.Run("gframe tags", func() {
		type User struct {
			Name     string `gframe:"title"`
			Password string `gframe:"-"`
		}

		users := []User{
			{Name: "Bob", Password: "secret"},
		}

		df, err := FromStructList(users)

		suite.Require().NoError(err)

		titleCol, err := df.GetColumn("title")
		suite.Require().NoError(err)
		suite.Equal(
			[]string{"Bob"}, titleCol.(*StringColumn).Data(),
		)

		_, err = df.GetColumn("Password")
		suite.Require().Error(err)
	})
}

func TestRangeSkip(t *testing.T) {
	suite.Run(t, &structSuite{})
}

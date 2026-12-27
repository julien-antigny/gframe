package internal

import (
	"path/filepath"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/parquet"
)

// ParquetFile writes df to a Parquet file in a temporary folder
// and returns a LazyFrame that reads it.
// Go removes the folder at the end of the test.
func (s *Suite) ParquetFile(df *gframe.DataFrame) *gframe.LazyFrame {
	path := filepath.Join(s.T().TempDir(), "input.parquet")
	s.Require().NoError(parquet.Write(path, df))
	return parquet.ScanParquet(path)
}

package parquet

import (
	"errors"
	"os"

	"github.com/julien-antigny/gframe"

	pq "github.com/parquet-go/parquet-go"
)

// SinkWriter writes DataFrame chunks to a Parquet file, one row group per chunk.
// The first chunk sets the schema. The next chunks must match it.
type SinkWriter struct {
	f      *os.File
	schema *pq.Schema
	writer *pq.GenericWriter[any]
}

// NewSinkWriter creates the Parquet file at path, or overwrites it.
// Call WriteChunk to add data.
// Always call Close at the end, even if no chunk was written.
func NewSinkWriter(path string) (*SinkWriter, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &SinkWriter{f: f}, nil
}

// WriteChunk writes df as one row group.
func (s *SinkWriter) WriteChunk(df *gframe.DataFrame) error {
	if s.writer == nil {
		schema, err := schemaFor(df)
		if err != nil {
			return err
		}
		s.schema = schema
		s.writer = pq.NewGenericWriter[any](s.f, schema)
	}

	rows, err := rowsFor(df, s.schema)
	if err != nil {
		return err
	}

	if _, err := s.writer.WriteRows(rows); err != nil {
		return err
	}

	return s.writer.Flush()
}

// Close finishes the file.
// If no chunk was written, the file has no schema and cannot be read.
func (s *SinkWriter) Close() error {
	if s.writer != nil {
		if err := s.writer.Close(); err != nil {
			return errors.Join(err, s.f.Close())
		}
	}

	return s.f.Close()
}

// WriteStream runs lf and writes the result to path, one row group per chunk.
func WriteStream(lf *gframe.LazyFrame, path string) error {
	sink, err := NewSinkWriter(path)
	if err != nil {
		return err
	}

	err = lf.CollectChunks(sink.WriteChunk)
	if closeErr := sink.Close(); err == nil {
		err = closeErr
	}

	return err
}

// WriteParquet writes df to path as a single row group.
// To write several row groups, call WriteChunk for each part of df,
// or use WriteStream with a chunked LazyFrame.
func WriteParquet(df *gframe.DataFrame, path string) error {
	sink, err := NewSinkWriter(path)
	if err != nil {
		return err
	}

	err = sink.WriteChunk(df)
	if closeErr := sink.Close(); err == nil {
		err = closeErr
	}

	return err
}

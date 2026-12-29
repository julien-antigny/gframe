package csv

import "github.com/julien-antigny/gframe"

type Options struct {
	Types      map[string]gframe.DType
	NullValues []string
	Separator  rune
	NoHeader   bool
}

type WriteOptions struct {
	Separator rune
	NoHeader  bool
	NullValue string
}

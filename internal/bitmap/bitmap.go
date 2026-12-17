// Package bitmap provides a compact bitmap that uses one bit per element.
// It supports And, Or and Not, and is used to filter columns quickly.
package bitmap

import "math/bits"

// Bitmap is a fixed-size set of bits stored in uint64 words.
// The zero value is not usable. Use [New] or [Full] to create a Bitmap.
type Bitmap struct {
	bits []uint64
	n    int
}

// New returns a Bitmap of size n with all bits set to 0.
//
// Example:
//
//	b := bitmap.New(100)
//	b.Set(42)
//	fmt.Println(b.IsSet(42)) // true
func New(n int) Bitmap {
	return Bitmap{
		bits: make([]uint64, (n+63)/64),
		n:    n,
	}
}

// Full returns a Bitmap of size n with all bits set to 1.
// Padding bits after the first n bits are 0.
func Full(n int) Bitmap {
	b := Bitmap{
		bits: make([]uint64, (n+63)/64),
		n:    n,
	}

	for i := range b.bits {
		b.bits[i] = ^uint64(0)
	}

	if extra := len(b.bits)*64 - n; extra > 0 {
		b.bits[len(b.bits)-1] = (1 << uint(64-extra)) - 1
	}

	return b
}

// Set sets the bit at index i to 1.
// It panics if i is out of range.
func (b Bitmap) Set(i int) {
	b.bits[i/64] |= 1 << uint(i%64)
}

// Clear sets the bit at index i to 0.
// It panics if i is out of range.
func (b Bitmap) Clear(i int) {
	b.bits[i/64] &^= 1 << uint(i%64)
}

// IsSet reports whether the bit at index i is set.
// It panics if i is out of range.
func (b Bitmap) IsSet(i int) bool {
	return (b.bits[i/64] & (1 << uint(i%64))) != 0
}

// Bits returns the underlying []uint64 slice.
// Padding bits after index n-1 are 0.
func (b Bitmap) Bits() []uint64 {
	return b.bits
}

// Count returns the number of bits set to 1.
func (b Bitmap) Count() int {
	count := 0
	for _, word := range b.bits {
		count += bits.OnesCount64(word)
	}
	return count
}

// And returns a new Bitmap with the bitwise AND of b and other.
// Both bitmaps must have the same size.
func (b Bitmap) And(other Bitmap) Bitmap {
	out := New(b.n)

	for i := range b.bits {
		out.bits[i] = b.bits[i] & other.bits[i]
	}

	return out
}

// Or returns a new Bitmap with the bitwise OR of b and other.
// Both bitmaps must have the same size.
func (b Bitmap) Or(other Bitmap) Bitmap {
	out := New(b.n)

	for i := range b.bits {
		out.bits[i] = b.bits[i] | other.bits[i]
	}

	return out
}

// Not returns a new Bitmap with all bits of b inverted.
// Padding bits after index n-1 stay 0.
func (b Bitmap) Not() Bitmap {
	out := New(b.n)

	for i := range b.bits {
		out.bits[i] = ^b.bits[i]
	}

	extra := len(b.bits)*64 - b.n
	if extra > 0 {
		validBits := 64 - extra
		mask := uint64(1<<validBits) - 1
		out.bits[len(out.bits)-1] &= mask
	}

	return out
}

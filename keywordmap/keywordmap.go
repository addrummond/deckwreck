// Package keywordmap provides a trie-based implementation of a map from strings
// to indices. Its intended use is mapping strings to indices into a list of
// keywords. Strings are considered as sequences of bytes.
//
// For typical keyword sets, membership tests using keywordmap are about 1.5 – 2
// times faster than tests using map[string]int (as benchmarked on an M1 MacBook
// Air).
//
// Internally, keywordmap constructs a compact trie backed by an array of
// unsigned integers. The default (and recommended) Trie type uses 16-bit
// integers. This is sufficient for realistically sized sets of keywords. You
// may use GenericTrie[uint32] for larger tries. However, this package is not
// optimized for dealing with large sets of keywords.
package keywordmap

import "golang.org/x/exp/constraints"

const (
	terminalSlot = 16
	nodeSize     = terminalSlot + 1
)

// Trie is the recommended instantiation of GenericTrie. A backing array of
// uint16 suffices for sets of keywords with no more than a few hundred members.
type Trie = GenericTrie[uint16]

// GenericTrie maps byte sequences to non-negative indices. I is the unsigned
// type used to store node numbers and one-based keyword indices. The zero
// value is empty. Copies can be read concurrently and updated independently.
type GenericTrie[I constraints.Unsigned] struct {
	// Keywords are broken into sequences of 4 bit 'nibbles', with high nibbles
	// coming before low nibbles. Each node in the trie therefore has at most 16
	// children. This makes it feasible to use an array to store the indices of
	// child nodes.
	//
	// Each trie node consists of (in order):
	//
	//     * 16 child node indices for every possible following nibble. 0 is used
	//       if there is no child for the relevant nibble. (As the trie is a
	//       tree, the root node cannot be the child of any node, so 0 could not
	//       be a valid child index.)
	//
	//     * 0 if no keyword terminates at this node, or 1 + i for the index i of
	//       the relevant keyword.
	//
	// The total size of each trie node is therefore 17 I-sized words.
	//
	// The root node is the second node in the slice. The first node is a
	// dummy 'nowhere node' that loops back on itself for all nibbles. This means
	// that a child index of zero doesn't necessarily have to be tested for at
	// each step. It's also possible just to keep looping round and round the
	// nowhere node until the input is exhausted.
	backingSlice []I
}

// ByteIndexable includes strings, byte slices and their named types.
type ByteIndexable interface {
	~string | ~[]byte
}

// MakeTrie calls MakeGenericTrie with the I type parameter set to uint16 (the
// recommended default). For duplicate keywords the last index wins.
func MakeTrie[T ByteIndexable](keywords []T) (Trie, bool) {
	return MakeGenericTrie[uint16](keywords)
}

// MakeGenericTrie maps each keyword to its position, including the empty
// keyword. For duplicate keywords the last index wins. If a node number or
// one-based keyword index cannot fit in I, it returns an empty trie and false.
func MakeGenericTrie[I constraints.Unsigned, T ByteIndexable](keywords []T) (GenericTrie[I], bool) {
	var b Builder[I]
	for i, k := range keywords {
		if !add(&b, k, i) {
			return MakeEmptyTrie[I](), false
		}
	}
	return b.Build(), true
}

// MakeEmptyTrie returns an empty trie.
func MakeEmptyTrie[I constraints.Unsigned]() GenericTrie[I] {
	return GenericTrie[I]{}
}

// Builder constructs a trie with custom indices. Its zero value is ready to
// use. A Builder must not be copied after first use.
type Builder[I constraints.Unsigned] struct {
	nodes []I
}

// Add sets the index for word, replacing any existing index. It returns false
// without changing the builder if index is negative, index+1 does not fit in I,
// or the trie would run out of node numbers.
func (b *Builder[I]) Add(word string, index int) bool {
	return add(b, word, index)
}

// AddBytes is like Add for a byte slice. It does not retain word.
func (b *Builder[I]) AddBytes(word []byte, index int) bool {
	return add(b, word, index)
}

// Build returns the completed trie and resets the builder to empty.
func (b *Builder[I]) Build() GenericTrie[I] {
	trie := GenericTrie[I]{b.nodes}
	b.nodes = nil
	return trie
}

// AddToTrie sets the index for word with the same semantics as Builder.Add.
// It copies the backing slice so that other copies of the trie are unaffected.
// Use a Builder for repeated insertions.
func AddToTrie[T ByteIndexable, I constraints.Unsigned](trie *GenericTrie[I], word T, wordIndex int) bool {
	b := Builder[I]{nodes: GetBackingSlice(*trie)}
	if !add(&b, word, wordIndex) {
		return false
	}
	*trie = b.Build()
	return true
}

func add[I constraints.Unsigned, T ByteIndexable](b *Builder[I], word T, index int) bool {
	max := uint64(^I(0))
	if index < 0 || uint64(index) >= max {
		return false
	}

	if len(b.nodes) == 0 {
		b.nodes = make([]I, 2*nodeSize)
	}
	off := 1
	for i := 0; i < len(word); i++ {
		for half, nibble := range [2]byte{word[i] >> 4, word[i] & 0xf} {
			slot := off*nodeSize + int(nibble)
			if child := b.nodes[slot]; child != 0 {
				off = int(child)
				continue
			}

			// At the first missing edge the entire remaining suffix is new.
			// Check its final node number before linking any of it.
			next := len(b.nodes) / nodeSize
			remaining := 2*uint64(len(word)-i) - uint64(half)
			if remaining > max-uint64(next-1) {
				return false
			}
			b.nodes[slot] = I(next)
			b.nodes = append(b.nodes, make([]I, nodeSize)...)
			off = next
		}
	}
	b.nodes[off*nodeSize+terminalSlot] = I(uint64(index) + 1)
	return true
}

// KeywordIndex returns the index associated with word, or -1 if absent.
func KeywordIndex[T ByteIndexable, I constraints.Unsigned](trie GenericTrie[I], word T) int {
	if len(trie.backingSlice) == 0 {
		return -1
	}

	off := 1

	for i := 0; i < len(word); i++ {
		// The dummy node lets us check for a missing edge just once per byte.
		off = int(trie.backingSlice[off*nodeSize+int(word[i]>>4)])
		off = int(trie.backingSlice[off*nodeSize+int(word[i]&0xf)])
		if off == 0 {
			return -1
		}
	}

	// Subtract in uint64 so MaxInt round-trips and a zero marker becomes -1.
	return int(uint64(trie.backingSlice[off*nodeSize+terminalSlot]) - 1)
}

// GetBackingSlice returns a copy of the trie's backing slice. This value (or
// another slice with the same contents) can be passed to
// MakeTrieFromBackingSlice. The return value serves no other purpose and has no
// defined interpretation.
func GetBackingSlice[I constraints.Unsigned](trie GenericTrie[I]) []I {
	a := make([]I, len(trie.backingSlice))
	copy(a, trie.backingSlice)
	return a
}

// MakeTrieFromBackingSlice uses the supplied slice directly. Use only data
// from GetBackingSlice and do not modify it while the trie is in use.
func MakeTrieFromBackingSlice[I constraints.Unsigned](slice []I) GenericTrie[I] {
	return GenericTrie[I]{slice}
}

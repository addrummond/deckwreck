package keywordmap

import (
	"math"
	"slices"
	"strings"
	"testing"

	"golang.org/x/exp/constraints"
)

func TestNodeCapacity(t *testing.T) {
	// Two reserved nodes plus two per byte fill all 256 node numbers.
	word := strings.Repeat("x", 127)
	var b Builder[uint8]
	if b.Add(word+"x", 0) || !b.Add(word, 1) || b.Add("y", 2) || !b.Add(word, 3) {
		t.Fatal("unexpected result at node capacity")
	}
	trie := b.Build()
	if len(trie.backingSlice) != 256*nodeSize || KeywordIndex(trie, word) != 3 {
		t.Fatal("expected a full trie with the updated index")
	}
	if trie, ok := MakeGenericTrie[uint8]([]string{"x", word + "x"}); ok || KeywordIndex(trie, "x") != -1 {
		t.Fatal("failed construction should return an empty trie")
	}
}

func TestIndexLimits(t *testing.T) {
	checkIndexLimits[uint8](t, 254)
	checkIndexLimits[uint16](t, 65534)
	checkIndexLimits[uint32](t, int(min(uint64(math.MaxInt), uint64(math.MaxUint32-1))))
	checkIndexLimits[uint64](t, math.MaxInt)
	checkIndexLimits[uint](t, math.MaxInt)
	checkIndexLimits[uintptr](t, math.MaxInt)
}

func checkIndexLimits[I constraints.Unsigned](t *testing.T, limit int) {
	t.Helper()
	var trie GenericTrie[I]
	if KeywordIndex(trie, "") != -1 || KeywordIndex(trie, "a") != -1 {
		t.Fatalf("%T zero value should be empty", trie)
	}
	if !AddToTrie(&trie, "a", limit) {
		t.Fatalf("%T rejected %d", trie, limit)
	}
	invalid := []int{-2, -1}
	if limit < math.MaxInt {
		invalid = append(invalid, limit+1, math.MaxInt)
	}
	for _, i := range invalid {
		if AddToTrie(&trie, "a", i) {
			t.Fatalf("%T accepted %d", trie, i)
		}
	}
	if got := KeywordIndex(trie, "a"); got != limit {
		t.Fatalf("%T returned %d, want %d", trie, got, limit)
	}
}

func TestBuilderReuse(t *testing.T) {
	var b Builder[uint16]
	word := []byte("abcd")
	if !b.AddBytes(word, 99) || !b.Add("", 7) {
		t.Fatal("failed to add words")
	}
	word[0] = 'x'
	first := b.Build()
	if !b.Add("abcd", 4) {
		t.Fatal("failed to reuse builder")
	}
	second := b.Build()
	if KeywordIndex(first, "abcd") != 99 || KeywordIndex(first, "") != 7 ||
		KeywordIndex(second, "abcd") != 4 || KeywordIndex(second, "") != -1 {
		t.Fatal("built tries should be independent")
	}
}

func TestTrieCopies(t *testing.T) {
	type token string
	type identifier []byte
	original, ok := MakeTrie([]token{"", "for", "form", "for"})
	if !ok || KeywordIndex(original, identifier("for")) != 3 || KeywordIndex(original, "") != 0 {
		t.Fatal("expected last index for duplicate and zero for empty keyword")
	}
	updated := original
	if !AddToTrie(&updated, identifier("for"), 7) || !AddToTrie(&updated, token("if"), 9) {
		t.Fatal("failed to update copy")
	}
	if KeywordIndex(original, "if") != -1 || KeywordIndex(original, "for") != 3 ||
		KeywordIndex(updated, "if") != 9 || KeywordIndex(updated, "for") != 7 {
		t.Fatal("changes should affect only the updated copy")
	}
}

func FuzzKeywordIndex(f *testing.F) {
	f.Add("for", "form", "fo")
	f.Add("", "", "a")
	f.Add("\xff\x00", "\x00", "\xff")
	f.Fuzz(func(t *testing.T, a, b, query string) {
		if len(a)+len(b) > 32767 {
			t.Skip()
		}
		words := []string{a, b}
		want := map[string]int{a: 0, b: 1}
		trie, ok := MakeTrie(words)
		if !ok {
			t.Fatal("keywords should fit in uint16 trie")
		}
		bytesTrie, ok := MakeTrie([][]byte{[]byte(a), []byte(b)})
		if !ok || !slices.Equal(GetBackingSlice(trie), GetBackingSlice(bytesTrie)) {
			t.Fatal("byte and string construction differ")
		}
		restored := MakeTrieFromBackingSlice(GetBackingSlice(trie))
		for _, word := range []string{a, b, query, "", a[:len(a)/2], b + "x"} {
			i, exists := want[word]
			if !exists {
				i = -1
			}
			if KeywordIndex(trie, word) != i || KeywordIndex(bytesTrie, []byte(word)) != i || KeywordIndex(restored, word) != i {
				t.Fatalf("lookup of %q should return %d", word, i)
			}
		}
	})
}

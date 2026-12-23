package keywordmap

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestMakeTrie(t *testing.T) {
	words := []string{"debu", "with", "and", "for", "case", "to", "form"}
	want := make(map[string]int)
	var byteWords [][]byte
	incremental := MakeEmptyTrie[uint16]()
	for i, word := range words {
		want[word] = i
		byteWords = append(byteWords, []byte(word))
		if !AddToTrie(&incremental, word, i) {
			t.Fatalf("failed to add %q", word)
		}
	}
	fromStrings, ok := MakeTrie(words)
	if !ok {
		t.Fatal("failed to construct trie from strings")
	}
	fromBytes, ok := MakeTrie(byteWords)
	if !ok {
		t.Fatal("failed to construct trie from bytes")
	}

	// Check every lowercase word up to four letters, including all keywords.
	var check func([]byte)
	check = func(word []byte) {
		i, found := want[string(word)]
		if !found {
			i = -1
		}
		if KeywordIndex(fromStrings, string(word)) != i ||
			KeywordIndex(fromBytes, word) != i || KeywordIndex(incremental, word) != i {
			t.Fatalf("expected index %d for %q", i, word)
		}
		if len(word) < 4 {
			for c := byte('a'); c <= 'z'; c++ {
				check(append(word, c))
			}
		}
	}
	check(make([]byte, 0, 4))
}

func TestTooBigTrie(t *testing.T) {
	var keywords []string
	for i := 0; i < 90000; i++ {
		keywords = append(keywords, fmt.Sprintf("%v", i))
	}
	trie, ok := MakeTrie(keywords)
	if ok {
		t.Errorf("Expecting trie to fail to be constructed")
	}

	// trie returned should be a dummy empty trie
	if KeywordIndex(trie, "foo") != -1 || KeywordIndex(trie, "bar") != -1 {
		t.Errorf("Expecting empty trie")
	}
}

func TestEmptyTrie(t *testing.T) {
	var keywords []string
	trie, ok := MakeTrie(keywords)
	if !ok {
		t.Errorf("Expecting trie to be constructed successfully")
	}

	if KeywordIndex(trie, "") != -1 {
		t.Errorf("Expecting empty string to be absent")
	}
	if KeywordIndex(trie, []byte{}) != -1 {
		t.Errorf("Expecting empty byte array to be absent")
	}

	for i := 0; i < 256; i++ {
		if KeywordIndex(trie, []byte{byte(i)}) != -1 {
			t.Errorf("Expecting one element byte array to be absent")
		}
		if KeywordIndex(trie, string([]byte{byte(i)})) != -1 {
			t.Errorf("Expecting one byte string to be absent")
		}
	}
}

func BenchmarkTrie(b *testing.B) {
	trie, ok := MakeTrie([]string{"debug", "with", "and", "for", "case", "to", "form"})
	if !ok {
		b.Errorf("Expecting trie to be constructed successfuly.")
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if KeywordIndex(trie, "cape") != -1 {
			panic("Internal error [1] in benchmark")
		}
		if KeywordIndex(trie, "dooby") != -1 {
			panic("Internal error [2] in benchmark")
		}
		if KeywordIndex(trie, "fudge") != -1 {
			panic("Internal error [3] in benchmark")
		}
		if KeywordIndex(trie, "case") == -1 {
			panic("Internal error [4] in benchmark")
		}
		if KeywordIndex(trie, "debug") == -1 {
			panic("Internal error [5] in benchmark")
		}
		if KeywordIndex(trie, "for") == -1 {
			panic("Internal error [6] in benchmark")
		}
		if KeywordIndex(trie, "form") == -1 {
			panic("Internal error [7] in benchmark")
		}
	}
}

func BenchmarkHash(b *testing.B) {
	keywords := map[string]int{
		"debug": 0,
		"with":  1,
		"and":   2,
		"for":   3,
		"case":  4,
		"to":    5,
		"form":  6,
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, ok := keywords["cape"]; ok {
			panic("Internal error [8] in benchmark")
		}
		if _, ok := keywords["dooby"]; ok {
			panic("Internal error [9] in benchmark")
		}
		if _, ok := keywords["fudge"]; ok {
			panic("Internal error [10] in benchmark")
		}
		if i, ok := keywords["case"]; !ok || i != 4 {
			panic("Internal error [11] in benchmark")
		}
		if i, ok := keywords["debug"]; !ok || i != 0 {
			panic("Internal error [12] in benchmark")
		}
		if i, ok := keywords["for"]; !ok || i != 3 {
			panic("Internal error [13] in benchmark")
		}
		if i, ok := keywords["form"]; !ok || i != 6 {
			panic("Internal error [14] in benchmark")
		}
	}
}

type TestData struct {
	Keywords []string
	ToTest   []string
	InTrie   []bool
}

const randSeed = 54321

func BenchmarkRandomTrie(b *testing.B) {
	source := rand.NewSource(randSeed)
	r := rand.New(source)

	td := getRandomTestData(r)
	trie, ok := MakeTrie(td.Keywords)
	if !ok {
		b.Errorf("Expecting trie to be constructed successfuly.")
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		for j, w := range td.ToTest {
			if td.InTrie[j] {
				if KeywordIndex(trie, w) == -1 {
					panic("Internal error [15] in benchmark")
				}
			} else {
				if KeywordIndex(trie, w) != -1 {
					panic("Internal error [16] in benchmark")
				}
			}
		}
	}
}

func BenchmarkRandomHash(b *testing.B) {
	source := rand.NewSource(randSeed)
	r := rand.New(source)

	td := getRandomTestData(r)
	keywords := make(map[string]int)
	for i, k := range td.Keywords {
		keywords[k] = i
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		for j, w := range td.ToTest {
			if td.InTrie[j] {
				if _, ok := keywords[w]; !ok {
					panic("Internal error [17] in benchmark")
				}
			} else {
				if _, ok := keywords[w]; ok {
					panic("Internal error [18] in benchmark")
				}
			}
		}
	}
}

// With current seed produces 236 keywords and 76 strings to test (including the
// 236 keywords).
func getRandomTestData(r *rand.Rand) (td TestData) {
	rand.Seed(randSeed)
	seen := make(map[string]struct{})

	var letterRunes = []rune("abcdefghijklmnopqrstuvwxyz")
	for i := 0; i < 200; i++ {
		var s string

		for {
			length := r.Intn(9) + 1
			var sb strings.Builder
			for j := 0; j < length; j++ {
				sb.WriteRune(letterRunes[r.Intn(len(letterRunes))])
			}

			s = sb.String()
			if _, ok := seen[s]; !ok {
				seen[s] = struct{}{}
				break
			}
		}

		if i%5 == 0 {
			td.Keywords = append(td.Keywords, s)
			td.ToTest = append(td.ToTest, s)
			td.InTrie = append(td.InTrie, true)

			// Add some prefixes to the trie
			if len(s) >= 3 {
				prefixLen := r.Intn(len(s)-1) + 1
				prefix := s[0:prefixLen]

				if _, ok := seen[prefix]; !ok {
					td.Keywords = append(td.Keywords, prefix)
					td.ToTest = append(td.ToTest, prefix)
					td.InTrie = append(td.InTrie, true)
					seen[prefix] = struct{}{}
				}
			}
		} else {
			td.ToTest = append(td.ToTest, s)
			td.InTrie = append(td.InTrie, false)
		}
	}

	return
}

package keywordmap

import (
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var corpusSum int

// BenchmarkGoParser replays identifiers and keywords in source order.
// One iteration scans the full list of words, excluding tokenization.
func BenchmarkGoParser(b *testing.B) {
	files, err := filepath.Glob(filepath.Join(runtime.GOROOT(), "src", "go", "parser", "*.go"))
	if err != nil {
		b.Fatal(err)
	}
	var words []string
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		var s scanner.Scanner
		s.Init(token.NewFileSet().AddFile(path, -1, len(src)), src, nil, 0)
		for {
			_, tok, literal := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.IDENT || tok.IsKeyword() {
				words = append(words, literal)
			}
		}
	}
	if len(words) == 0 {
		b.Skip("Go parser source unavailable")
	}

	var keywords []string
	indices := make(map[string]int)
	for tok := token.BREAK; tok <= token.VAR; tok++ {
		keywords = append(keywords, tok.String())
		indices[tok.String()] = len(keywords) // one-based so misses return zero
	}
	trie, ok := MakeTrie(keywords)
	if !ok {
		b.Fatal("Go keywords should fit")
	}
	b.Run("Trie", func(b *testing.B) {
		sum := 0
		for i := 0; i < b.N; i++ {
			for _, word := range words {
				sum += KeywordIndex(trie, word) + 1
			}
		}
		corpusSum = sum
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(words)), "ns/lookup")
	})
	b.Run("Map", func(b *testing.B) {
		sum := 0
		for i := 0; i < b.N; i++ {
			for _, word := range words {
				sum += indices[word]
			}
		}
		corpusSum = sum
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(words)), "ns/lookup")
	})
}

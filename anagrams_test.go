package kowalski

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnagrams(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"exact match", "foo", []string{"foo"}},
		{"anagram match", "oof", []string{"foo"}},
		{"exact match with one wildcard", "fo?", []string{"foo"}},
		{"anagram match with one wildcard", "oo?", []string{"foo"}},
		{"exact match with two wildcards", "f??", []string{"foo"}},
		{"anagram match with two wildcards", "?f?", []string{"foo"}},
		{"exact match with all wildcards", "????", []string{"quux"}},
		{"multiple exact matches with one wildcard", "ba?", []string{"bar", "baz"}},
		{"multiple anagram matches with one wildcard", "b?a", []string{"bar", "baz"}},
		{"multiple exact matches with all wildcards", "???", []string{"bar", "baz", "foo"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := Anagram(context.Background(), testChecker, tt.query); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Anagram() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMultiAnagrams(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  []string
	}{
		// All the normal behaviour should work
		{"exact match", "foo", []string{"foo"}},
		{"anagram match", "oof", []string{"foo"}},
		{"exact match with one wildcard", "fo?", []string{"foo"}},
		{"anagram match with one wildcard", "oo?", []string{"foo"}},
		{"exact match with two wildcards", "f??", []string{"foo"}},
		{"anagram match with two wildcards", "?f?", []string{"foo"}},
		{"exact match with all wildcards", "????", []string{"quux"}},
		{"multiple exact matches with one wildcard", "ba?", []string{"bar", "baz"}},
		{"multiple anagram matches with one wildcard", "b?a", []string{"bar", "baz"}},
		{"multiple exact matches with all wildcards", "???", []string{"bar", "baz", "foo"}},
		// And new multi-word behaviour should too
		{"two words", "bfaozo", []string{"baz foo"}},
		{"two words with wildcards", "bfao?o", []string{"bar foo", "baz foo"}},
		{"three words", "barbazfoo", []string{"bar baz foo"}},
		{"repeated word", "FOOfoo", []string{"foo foo"}},
		{"wildcard and matching literals", "fo?foo", []string{"foo foo"}},
		{"no match", "xyz", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MultiAnagram(context.Background(), testChecker, tt.query)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMultiAnagram_wordBoundaries(t *testing.T) {
	checker, err := CreateSpellChecker(strings.NewReader("a\naa\naaa\naaaa\n"), 10)
	require.NoError(t, err)

	got, err := MultiAnagram(context.Background(), checker, "aaaaaa")
	require.NoError(t, err)
	assert.Equal(t, []string{"aa aa aa", "aa aaaa", "aaa aaa"}, got)
}

func TestMultiAnagram_cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := MultiAnagram(ctx, testChecker, "barbazfoo")
	assert.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, got)
}

func TestMultiAnagram_tooManyCandidates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := MultiAnagram(ctx, allTwoLetterWordsChecker(t), "??????")
	assert.ErrorIs(t, err, ErrTooManyCandidates)
}

func TestMultiAnagram_tooManyPrefixes(t *testing.T) {
	// An odd number of letters can't be split into two-letter words.
	// The limit must still apply before any complete matches are found.
	got, err := MultiAnagram(t.Context(), allTwoLetterWordsChecker(t), "???????")
	assert.ErrorIs(t, err, ErrTooManyCandidates)
	assert.Nil(t, got)
}

func BenchmarkMultiAnagram(b *testing.B) {
	f, err := os.Open("models/enable.wl")
	require.NoError(b, err)
	defer f.Close()
	checker, err := LoadSpellChecker(f)
	require.NoError(b, err)

	for _, word := range []string{"triangle", "listen?", "railsafety"} {
		b.Run(word, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := MultiAnagram(context.Background(), checker, word); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestPermute(t *testing.T) {
	tests := []struct {
		name       string
		input      []byte
		swapBefore int
		want       []byte
	}{
		{"Simple permutation 1", []byte("abc"), 3, []byte("acb")},
		{"Simple permutation 2", []byte("acb"), 3, []byte("bac")},
		{"Simple permutation 3", []byte("bac"), 3, []byte("bca")},
		{"Simple permutation 4", []byte("bca"), 3, []byte("cab")},
		{"Simple permutation 5", []byte("cab"), 3, []byte("cba")},
		{"Simple permutation 6", []byte("cba"), 3, nil},
		{"SwapBefore 1", []byte("abc"), 1, []byte("bac")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := permute(tt.input, tt.swapBefore); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("permute() = %v, want %v", string(got), string(tt.want))
			}
		})
	}
}

package kowalski

import (
	"bytes"
	"context"
	"slices"
	"sort"
	"strings"
)

// Anagram finds all single-word anagrams of the given word, expanding '?' as a single wildcard character
func Anagram(ctx context.Context, checker *SpellChecker, word string) ([]string, error) {
	var (
		res        []string
		swapBefore = len(word)
	)

	sortedWord := func(w string) string {
		s := strings.Split(strings.ToLower(w), "")
		sort.Strings(s)
		return strings.Join(s, "")
	}(word)

	for w := []byte(sortedWord); w != nil; w = permute(w, swapBefore+1) {
		matches, count, err := findMatch(ctx, checker, string(w), false, 0)
		if err != nil {
			return nil, err
		}

		if len(matches) > 0 {
			res = append(res, matches...)
			if len(res) > maxCandidates {
				return nil, ErrTooManyCandidates
			}
			swapBefore = len(word)
		} else {
			swapBefore = count
		}
	}

	sort.Strings(res)
	return slices.Compact(res), nil
}

// MultiAnagram finds all single- and multi-word anagrams of the given word, expanding '?' as a single wildcard
// character. Words of at least two letters are returned in lexicographic order, e.g. "bar foo" but not "foo bar".
func MultiAnagram(ctx context.Context, checker *SpellChecker, word string) ([]string, error) {
	word = strings.ToLower(word)
	s := multiAnagramSearch{checker: checker}
	for i := range len(word) {
		s.counts[word[i]]++
	}
	if s.counts['?'] > 0 {
		s.wildcardCandidates = make([]int, len(word))
	}

	// Visit each possible letter once, in lexical order.
	for c, count := range s.counts {
		wildcard := s.counts['?'] > 0 && c >= 'a' && c <= 'z'
		if c != '?' && (count > 0 || wildcard) {
			s.letters = append(s.letters, byte(c))
		}
	}

	phrase := make([]byte, 0, len(word)+len(word)/minAnagramWordLength)
	if err := s.search(ctx, phrase, 0, len(word), nil); err != nil {
		return nil, err
	}
	return s.matches, nil
}

// TODO: Allow configuring the minimum length.
const minAnagramWordLength = 2

type multiAnagramSearch struct {
	checker            *SpellChecker
	counts             [256]int
	letters            []byte
	wildcardCandidates []int
	matches            []string
}

// search extends the word at phrase[start:] using the remaining letters. Only
// completed matches need a copy of the shared phrase buffer.
func (s *multiAnagramSearch) search(ctx context.Context, phrase []byte, start, remaining int, previous []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	word := phrase[start:]
	if len(word) >= minAnagramWordLength && bytes.Compare(word, previous) >= 0 && s.checker.Valid(string(word)) {
		if remaining == 0 {
			if len(s.matches) >= maxCandidates {
				return ErrTooManyCandidates
			}
			s.matches = append(s.matches, string(phrase))
		} else if remaining >= minAnagramWordLength {
			// A space sorts before a letter, so try a word break before extending the word.
			if err := s.search(ctx, append(phrase, ' '), len(phrase)+1, remaining, word); err != nil {
				return err
			}
		}
	}
	if remaining == 0 {
		return nil
	}

	for _, letter := range s.letters {
		// Spending a literal before a wildcard gives each spelling just one path.
		tile := letter
		if s.counts[tile] == 0 {
			if s.counts['?'] == 0 || letter < 'a' || letter > 'z' {
				continue
			}
			tile = '?'
		}

		next := append(phrase, letter)
		prefix := next[start:]
		// A shorter prefix of the previous word can still grow past it.
		if bytes.Compare(prefix, previous) < 0 && !bytes.HasPrefix(previous, prefix) {
			continue
		}
		if !s.checker.Prefix(string(prefix)) {
			continue
		}

		// Bound wildcard expansion at each depth even when no phrase can finish.
		if tile == '?' {
			s.wildcardCandidates[remaining-1]++
			if s.wildcardCandidates[remaining-1] > maxCandidates {
				return ErrTooManyCandidates
			}
		}

		s.counts[tile]--
		if err := s.search(ctx, next, start, remaining-1, previous); err != nil {
			return err
		}
		s.counts[tile]++
	}
	return nil
}

// permute returns the next permutation of the given input, in lexicographical order.
// swapBefore can be used to force a swap within a certain number characters (i.e., skip all permutations that
// affect characters after the one with index swapBefore).
func permute(input []byte, swapBefore int) []byte {
	if swapBefore < len(input)-1 {
		input = append(input[0:swapBefore], func(w []byte) []byte {
			s := strings.Split(string(w), "")
			sort.Strings(s)
			return reverse([]byte(strings.Join(s, "")), 0)
		}(input[swapBefore:])...)
	}

	k, l := -1, -1
	for i := range input {
		if i+1 < len(input) && input[i] < input[i+1] {
			k = i
			l = -1
		} else if k >= 0 && input[k] < input[i] {
			l = i
		}
	}

	if k == -1 {
		return nil
	}

	input[k], input[l] = input[l], input[k]
	return reverse(input, k+1)
}

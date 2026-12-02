package main

import "strings"

func caesar(text string, shift int, decode bool, trace bool) result {
	if decode {
		// Restrict the shift first so negation is defined even at MinInt.
		shift = -(shift % 26)
	}
	return mapLetters(text, trace, func(position int, offset int) int {
		return wrap(offset+shift%26, 26)
	})
}

// legacyCaesar keeps the printable alphabet used by the original flags.
func legacyCaesar(text string, decode bool) string {
	shift := 3
	if decode {
		shift = -shift
	}
	return strings.Map(func(r rune) rune {
		i := strings.IndexRune(legacyAlphabet, r)
		if i < 0 {
			return r
		}
		return rune(legacyAlphabet[wrap(i+shift, len(legacyAlphabet))])
	}, text)
}

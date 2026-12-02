package main

import (
	"fmt"
	"strings"
)

func vigenere(text, key string, decode bool, trace bool) (result, error) {
	if len(key) == 0 {
		return result{}, fmt.Errorf("Vigenère requires a key with one or more letters")
	}
	shifts := make([]int, 0, len(key))
	for _, r := range key {
		base, ok := alphabetBase(r)
		if !ok {
			return result{}, fmt.Errorf("the Vigenère key must contain only A–Z letters")
		}
		s := int(r - base)
		if decode {
			s = -s
		}
		shifts = append(shifts, s)
	}
	return mapLetters(text, trace, func(position int, offset int) int {
		return wrap(offset+shifts[position%len(shifts)], 26)
	}), nil
}

func legacyVigenere(text, key string, decode bool) (string, error) {
	if key == "" {
		return "", fmt.Errorf("Vigenère requires a key")
	}
	for _, r := range key {
		if !strings.ContainsRune(legacyAlphabet, r) {
			return "", fmt.Errorf("legacy Vigenère uses the printable ASCII alphabet")
		}
	}
	var out strings.Builder
	i := 0
	for _, r := range text {
		index := strings.IndexRune(legacyAlphabet, r)
		if index < 0 {
			out.WriteRune(r)
		} else {
			shift := strings.IndexByte(legacyAlphabet, key[i%len(key)])
			if decode {
				shift = -shift
			}
			out.WriteByte(legacyAlphabet[wrap(index+shift, len(legacyAlphabet))])
		}
		i++
	}
	return out.String(), nil
}

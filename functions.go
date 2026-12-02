package main

import (
	"fmt"
	"strings"
)

const legacyAlphabet = "!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
const maxTextBytes = 64 * 1024
const maxSteps = 120

type step struct {
	Input  string `json:"input"`
	Output string `json:"output"`
	Letter bool   `json:"letter"`
}

type result struct {
	Text  string `json:"text"`
	Steps []step `json:"steps,omitempty"`
}

type request struct {
	Method    string `json:"method"`
	Operation string `json:"operation"`
	Text      string `json:"text"`
	Shift     int    `json:"shift"`
	Key       string `json:"key"`
}

func transform(req request, trace bool) (result, error) {
	if len(req.Text) > maxTextBytes {
		return result{}, fmt.Errorf("message exceeds %d bytes", maxTextBytes)
	}
	if req.Operation != "encode" && req.Operation != "decode" {
		return result{}, fmt.Errorf("choose encode or decode")
	}
	decode := req.Operation == "decode"
	switch req.Method {
	case "caesar":
		return caesar(req.Text, req.Shift, decode, trace), nil
	case "vigenere":
		return vigenere(req.Text, req.Key, decode, trace)
	default:
		return result{}, fmt.Errorf("choose caesar or vigenere")
	}
}

func alphabetBase(char rune) (rune, bool) {
	switch {
	case 'A' <= char && char <= 'Z':
		return 'A', true
	case 'a' <= char && char <= 'z':
		return 'a', true
	default:
		return 0, false
	}
}

// wrap implements a positive modulo, including for backward shifts.
func wrap(index, size int) int {
	return (index%size + size) % size
}

func mapLetters(text string, trace bool, shift func(position, offset int) int) result {
	var out strings.Builder
	var result result
	position := 0
	for _, char := range text {
		base, isLetter := alphabetBase(char)
		mapped := char
		if isLetter {
			mapped = base + rune(shift(position, int(char-base)))
			position++
		}
		out.WriteRune(mapped)
		if trace && len(result.Steps) < maxSteps {
			result.Steps = append(result.Steps, step{string(char), string(mapped), isLetter})
		}
	}
	result.Text = out.String()
	return result
}

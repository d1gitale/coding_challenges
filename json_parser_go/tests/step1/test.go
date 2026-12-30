package step1

import (
	"jason/pkg"
	"jason/tests"
	"testing"
)

func InvalidJSONTest(t *testing.T) {
	file := tests.OpenFile("tests/step1/invalid.json", t)
	var jsonBytes []byte
	file.Read(jsonBytes)
	json := string(jsonBytes)

	tokens := pkg.Tokenize(json)
	if tokens != nil {
		t.Fatalf("lexer failed, tokens: %v", tokens)
	}

	code := pkg.Parse(tokens)
	if code != 1 {
		t.Fatalf("parser failed, code: %d", code)
	}
}

func ValidJSONTest(t *testing.T) {
	file := tests.OpenFile("tests/step1/valid.json", t)
	var jsonBytes []byte
	file.Read(jsonBytes)
	json := string(jsonBytes)

	tokens := pkg.Tokenize(json)
	valid := []pkg.Token{pkg.Token("{"), pkg.Token("}")}

	for i := 0; i < len(json); i++ {
		if tokens[i] != valid[i] {
			t.Fatalf("token %d is incorrect: expected '%s', got '%s'", i, valid[i], tokens[i])
		}
	}

	code := pkg.Parse(tokens)
	if code != 0 {
		t.Fatalf("parser failed, code: %d", code)
	}
}

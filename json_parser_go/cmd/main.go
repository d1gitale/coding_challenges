package main

import (
	"flag"
	"jason/pkg"
	"log"
	"os"
)

func main() {
	errorCodes := map[int]string{
		1: "invalid symbol",
	}
	fn := *flag.String("filename", "", "name of a json file")
	file, err := os.Open(fn)
	if err != nil {
		log.Fatalf("failed to open %s: %v", fn, err)
	}

	var jsonBytes []byte
	file.Read(jsonBytes)
	json := string(jsonBytes)

	tokens := pkg.Tokenize(json)
	code := pkg.Parse(tokens)

	if code != 0 {
		log.Fatalf("failed to parse %s: %s", fn, errorCodes[code])
	}
}

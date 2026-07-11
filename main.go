package main

import (
	"flag"
	"io"
	"log"
	"os"
	"time"
)

func main() {
	verbose := flag.Bool("v", false, "verbose log output")
	format := flag.String("format", "jsonl", "output format: json or jsonl")
	flag.Parse()

	if !*verbose {
		log.SetOutput(io.Discard)
	}

	var words []string
	var err error

	if flag.NArg() > 0 {
		words, err = ReadWordsArgs(flag.Args())
	} else {
		words, err = ReadWordsStdin()
	}
	if err != nil {
		log.Fatalf("read words: %v", err)
	}

	log.Printf("Loaded %d unique words", len(words))

	start := time.Now()
	log.Printf("Starting scrape of %d words (pool size=%d)...", len(words), poolSize)

	data := ScrapeWords(words)

	log.Printf("Scraped %d/%d words in %v", len(data), len(words), time.Since(start).Round(time.Second))

	switch *format {
	case "json":
		err = WriteJSON(os.Stdout, data)
	case "jsonl":
		err = WriteJSONL(os.Stdout, data)
	default:
		log.Fatalf("unknown format: %s (use json or jsonl)", *format)
	}
	if err != nil {
		log.Fatalf("write output: %v", err)
	}

	if len(data) < len(words) {
		log.Printf("WARNING: %d words failed to scrape", len(words)-len(data))
		os.Exit(1)
	}

}

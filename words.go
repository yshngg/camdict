package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func ReadWordsFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	seen := make(map[string]bool)
	var words []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		w := strings.TrimSpace(sc.Text())
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		words = append(words, w)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	sort.Strings(words)
	return words, nil
}

func ReadWordsArgs(args []string) ([]string, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("no words provided")
	}
	seen := make(map[string]bool)
	var words []string
	for _, w := range args {
		w = strings.TrimSpace(w)
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		words = append(words, w)
	}
	sort.Strings(words)
	return words, nil
}

func ReadWordsStdin() ([]string, error) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, err
	}
	raw := strings.Fields(string(data))
	if len(raw) == 0 {
		return nil, fmt.Errorf("no words provided via stdin")
	}
	seen := make(map[string]bool)
	var words []string
	for _, w := range raw {
		w = strings.TrimSpace(w)
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		words = append(words, w)
	}
	sort.Strings(words)
	return words, nil
}

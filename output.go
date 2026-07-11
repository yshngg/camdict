package main

import (
	"encoding/json"
	"io"
	"sort"
)

type outputEntry struct {
	Word string   `json:"word"`
	Data WordData `json:"data"`
}

func WriteJSON(w io.Writer, data map[string]*WordData) error {
	entries := make([]outputEntry, 0, len(data))
	for wd, d := range data {
		entries = append(entries, outputEntry{Word: wd, Data: *d})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Word < entries[j].Word
	})

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(entries)
}

func WriteJSONL(w io.Writer, data map[string]*WordData) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	for wd, d := range data {
		entry := outputEntry{Word: wd, Data: *d}
		if err := enc.Encode(entry); err != nil {
			return err
		}
	}
	return nil
}

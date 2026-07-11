# camdict

Fetches [Cambridge Dictionary](https://dictionary.cambridge.org/dictionary/english-chinese-simplified) English-to-Chinese-Simplified translations, pronunciations, and example sentences.

## Usage

```bash
# Build
go build -o camdict .

# CLI arguments (space-separated)
./camdict hello world

# Stdin (space or newline separated)
cat words.txt | ./camdict

# Pretty-printed JSON instead of JSONL
./camdict -format json hello world

# Verbose logging (progress, errors, timing)
./camdict -v hello world
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-v` | `false` | Enable verbose logging (progress, skips, timing) |
| `-format` | `jsonl` | Output format — `json` or `jsonl` |

## Output Formats

### JSONL (default) — one object per line

```jsonl
{"word":"hello","data":{"pronunciation":{"uk":"həˈləʊ","us":"həˈloʊ"},"audio":{"uk":"https://...mp3","us":"https://...mp3"},"senses":[{"pos":"exclamation","definitions":[{"en":"used when meeting or greeting someone","zh":"喂，你好（用于问候或打招呼）","examples":[{"en":"Hello, Paul.","zh":"“你好，保罗。”"}]}]}]}}
```

### JSON — pretty-printed array

```json
[
  {
    "word": "hello",
    "data": {
      "pronunciation": { "uk": "həˈləʊ", "us": "həˈloʊ" },
      "audio": { "uk": "https://...mp3", "us": "https://...mp3" },
      "senses": [
        {
          "pos": "exclamation",
          "definitions": [
            {
              "en": "used when meeting or greeting someone",
              "zh": "喂，你好（用于问候或打招呼）",
              "examples": [
                { "en": "Hello, Paul.", "zh": "“你好，保罗。”" }
              ]
            }
          ]
        }
      ]
    }
  }
]
```

## Data Structure

| Field | Type | Description |
|-------|------|-------------|
| `pronunciation.uk` | string | UK IPA |
| `pronunciation.us` | string | US IPA |
| `audio.uk` | string | UK pronunciation MP3 URL |
| `audio.us` | string | US pronunciation MP3 URL |
| `senses[].pos` | string | Part of speech |
| `senses[].definitions[].en` | string | English definition |
| `senses[].definitions[].zh` | string | Chinese translation |
| `senses[].definitions[].examples[].en` | string | Example sentence (English) |
| `senses[].definitions[].examples[].zh` | string | Example sentence (Chinese) |

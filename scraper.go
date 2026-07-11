package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	baseURL  = "https://dictionary.cambridge.org/dictionary/english-chinese-simplified"
	maxRetry = 3
	poolSize = 5
)

type PronData struct {
	UK string `json:"uk"`
	US string `json:"us"`
}

type Example struct {
	En string `json:"en"`
	Zh string `json:"zh"`
}

type Definition struct {
	English  string    `json:"en"`
	Chinese  string    `json:"zh"`
	Examples []Example `json:"examples"`
}

type SenseGroup struct {
	POS         string       `json:"pos"`
	Definitions []Definition `json:"definitions"`
}

type WordData struct {
	Pronunciation PronData     `json:"pronunciation"`
	Audio         PronData     `json:"audio"`
	Senses        []SenseGroup `json:"senses"`
}

type scrapeJob struct {
	word  string
	index int
}

type scrapeResult struct {
	index int
	word  string
	data  *WordData
	err   error
}

var (
	audioRE   = regexp.MustCompile(`<source type="audio/mpeg" src="(/media/[^"]+\.mp3)"`)
	stripTags = regexp.MustCompile(`<[^>]*>`)
)

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:    poolSize,
		MaxConnsPerHost: poolSize,
	},
}

var (
	progressMu    sync.Mutex
	progressCount int
	totalWords    int
)

func ScrapeWords(words []string) map[string]*WordData {
	totalWords = len(words)
	progressCount = 0
	results := make([]scrapeResult, len(words))
	jobs := make(chan scrapeJob, len(words))
	var wg sync.WaitGroup

	for i := 0; i < poolSize; i++ {
		wg.Add(1)
		go worker(&wg, jobs, results)
	}

	for i, w := range words {
		jobs <- scrapeJob{word: w, index: i}
	}
	close(jobs)

	wg.Wait()

	out := make(map[string]*WordData, len(words))
	for _, r := range results {
		if r.err != nil {
			log.Printf("[SKIP] %s: %v", r.word, r.err)
			continue
		}
		if r.data != nil {
			out[r.word] = r.data
		}
	}
	return out
}

func worker(wg *sync.WaitGroup, jobs <-chan scrapeJob, results []scrapeResult) {
	defer wg.Done()

	for job := range jobs {
		scrapeWord(job, results)
		delay := time.Duration(800+rand.Intn(1200)) * time.Millisecond
		time.Sleep(delay)
	}
}

func scrapeWord(job scrapeJob, results []scrapeResult) {
	wordURL := fmt.Sprintf("%s/%s", baseURL, job.word)

	var body []byte
	var lastErr error

	for attempt := 0; attempt < maxRetry; attempt++ {
		req, err := http.NewRequest("GET", wordURL, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9,zh-CN;q=0.8")

		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 2 * time.Second)
			continue
		}

		body, err = io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt+1) * 2 * time.Second)
			continue
		}

		break
	}

	if body == nil {
		results[job.index] = scrapeResult{index: job.index, word: job.word, err: fmt.Errorf("failed after %d retries: %w", maxRetry, lastErr)}
		return
	}

	data := parsePage(string(body))
	if data == nil {
		results[job.index] = scrapeResult{index: job.index, word: job.word, err: fmt.Errorf("page not found or empty")}
		reportProgress(job.word, true)
		return
	}
	results[job.index] = scrapeResult{index: job.index, word: job.word, data: data}
	reportProgress(job.word, false)
}

func reportProgress(word string, failed bool) {
	progressMu.Lock()
	progressCount++
	n := progressCount
	progressMu.Unlock()

	if n%100 == 0 || n == totalWords || n == 1 {
		status := "ok"
		if failed {
			status = "FAIL"
		}
		log.Printf("[%d/%d] %s %s", n, totalWords, status, word)
	}
}

func parsePage(html string) *WordData {
	pron := extractIPA(html)
	audio := extractAudio(html)
	senses := extractSenses(html)

	if len(senses) == 0 {
		return nil
	}

	return &WordData{
		Pronunciation: pron,
		Audio:         audio,
		Senses:        senses,
	}
}

func extractIPA(html string) PronData {
	var prons PronData
	dpronRE := regexp.MustCompile(`<span class="(uk|us) dpron-i ">`)
	matches := dpronRE.FindAllStringSubmatchIndex(html, -1)

	for _, m := range matches {
		region := html[m[2]:m[3]]
		blockStart := m[1]

		ipaStart := strings.Index(html[blockStart:], `<span class="ipa`)
		if ipaStart < 0 {
			continue
		}
		ipaTagStart := blockStart + ipaStart
		contentStart := strings.Index(html[ipaTagStart:], ">")
		if contentStart < 0 {
			continue
		}
		contentStart = ipaTagStart + contentStart + 1
		ipaText := extractUntilSpanClose(html[contentStart:])
		ipaText = cleanText(ipaText)

		if region == "uk" && prons.UK == "" {
			prons.UK = ipaText
		} else if region == "us" && prons.US == "" {
			prons.US = ipaText
		}
	}
	return prons
}

func extractAudio(html string) PronData {
	var audio PronData
	base := "https://dictionary.cambridge.org"
	matches := audioRE.FindAllStringSubmatch(html, -1)
	for _, m := range matches {
		path := m[1]
		if strings.Contains(path, "/uk_pron/") && audio.UK == "" {
			audio.UK = base + path
		}
		if strings.Contains(path, "/us_pron/") && audio.US == "" {
			audio.US = base + path
		}
	}
	return audio
}

func extractSenses(html string) []SenseGroup {
	var senses []SenseGroup

	// Try entry-body__el first (standard words + phrasal verbs)
	entries := splitByTagPrefix(html, `entry-body__el`)
	// If none found, try idiom-block (idioms)
	if len(entries) == 0 {
		entries = splitByTagPrefix(html, `idiom-block`)
	}

	for _, entry := range entries {
		pos := extractTagContent(entry, `<span class="pos dpos"`, "span")
		pos = cleanText(pos)

		// Split by sense-body to get each definition within this POS
		senseBlocks := splitByTagPrefix(entry, `sense-body dsense_b`)

		var defs []Definition
		for _, block := range senseBlocks {
			def := extractDefinition(block)
			if def != nil && (def.English != "" || def.Chinese != "") {
				defs = append(defs, *def)
			}
		}

		if len(defs) > 0 {
			senses = append(senses, SenseGroup{POS: pos, Definitions: defs})
		}
	}

	return senses
}

func extractDefinition(block string) *Definition {
	// English definition
	eng := ""
	engStart := strings.Index(block, `<div class="def ddef_d db">`)
	if engStart >= 0 {
		engStart += len(`<div class="def ddef_d db">`)
		engEnd := strings.Index(block[engStart:], `</div>`)
		if engEnd >= 0 {
			eng = cleanText(block[engStart : engStart+engEnd])
		}
	}

	// Chinese translation
	zh := ""
	zhClassPos := strings.Index(block, `class="trans dtrans dtrans-se`)
	if zhClassPos >= 0 {
		tagEnd := strings.Index(block[zhClassPos:], ">")
		if tagEnd >= 0 {
			contentStart := zhClassPos + tagEnd + 1
			zh = cleanText(extractUntilSpanClose(block[contentStart:]))
		}
	}

	// Examples
	examples := extractExamplesFromBlock(block)

	if eng == "" && zh == "" {
		return nil
	}

	return &Definition{
		English:  eng,
		Chinese:  zh,
		Examples: examples,
	}
}

func extractExamplesFromBlock(block string) []Example {
	examples := make([]Example, 0)

	// Main examples with translations
	exampDivs := splitByTagPrefix(block, `examp dexamp`)
	for _, ex := range exampDivs {
		en := extractExampleEN(ex)
		zh := extractExampleZH(ex)
		if en != "" {
			examples = append(examples, Example{En: en, Zh: zh})
		}
	}

	// More examples (li items, no translations)
	morePattern := `<li class="eg dexamp hax">`
	pos := 0
	for {
		start := strings.Index(block[pos:], morePattern)
		if start < 0 {
			break
		}
		start += pos + len(morePattern)
		end := strings.Index(block[start:], `</li>`)
		if end < 0 {
			break
		}
		en := cleanText(block[start : start+end])
		if en != "" {
			examples = append(examples, Example{En: en, Zh: ""})
		}
		pos = start + end
	}

	return examples
}

func extractExampleEN(block string) string {
	parts := []string{}

	luStart := strings.Index(block, `class="lu dlu"`)
	if luStart >= 0 {
		tagEnd := strings.Index(block[luStart:], ">")
		if tagEnd >= 0 {
			contentStart := luStart + tagEnd + 1
			text := extractUntilSpanClose(block[contentStart:])
			text = cleanText(text)
			if text != "" {
				parts = append(parts, text)
			}
		}
	}

	egStart := strings.Index(block, `class="eg deg"`)
	if egStart >= 0 {
		tagEnd := strings.Index(block[egStart:], ">")
		if tagEnd >= 0 {
			contentStart := egStart + tagEnd + 1
			text := extractUntilSpanClose(block[contentStart:])
			text = cleanText(text)
			if text != "" {
				parts = append(parts, text)
			}
		}
	}

	return strings.Join(parts, " ")
}

func extractExampleZH(block string) string {
	start := strings.Index(block, `lang="zh-Hans">`)
	if start < 0 {
		return ""
	}
	start += len(`lang="zh-Hans">`)
	end := strings.Index(block[start:], `</span>`)
	if end < 0 {
		return ""
	}
	return cleanText(block[start : start+end])
}

func extractTagContent(html, openTag, tag string) string {
	start := strings.Index(html, openTag)
	if start < 0 {
		return ""
	}
	tagEnd := strings.Index(html[start:], ">")
	if tagEnd < 0 {
		return ""
	}
	contentStart := start + tagEnd + 1

	closeTag := fmt.Sprintf("</%s>", tag)
	end := strings.Index(html[contentStart:], closeTag)
	if end < 0 {
		return ""
	}
	return html[contentStart : contentStart+end]
}

func splitByTagPrefix(html, tagMarker string) []string {
	var result []string
	pos := 0
	for {
		// Find the marker string (e.g., "entry-body__el")
		markerPos := strings.Index(html[pos:], tagMarker)
		if markerPos < 0 {
			break
		}
		markerPos += pos

		// Walk backward to find the opening <div
		divStart := strings.LastIndex(html[:markerPos], "<div")
		if divStart < 0 || markerPos-divStart > 200 {
			pos = markerPos + 1
			continue
		}

		// Find the '>' that closes this opening tag
		tagClose := strings.Index(html[divStart:], ">")
		if tagClose < 0 {
			break
		}
		contentStart := divStart + tagClose + 1

		depth := 0
		end := -1
		for i := contentStart; i < len(html); {
			if html[i] == '<' {
				isOpen := strings.HasPrefix(html[i:], "<div ") || strings.HasPrefix(html[i:], "<div>")
				isClose := strings.HasPrefix(html[i:], "</div")
				if isClose {
					closeEnd := strings.Index(html[i:], ">")
					if closeEnd < 0 {
						break
					}
					if depth == 0 {
						end = i + closeEnd + 1
						break
					}
					depth--
					i += closeEnd + 1
					continue
				}
				if isOpen {
					depth++
				}
			}
			i++
		}

		if end < 0 {
			result = append(result, html[contentStart:])
			break
		}

		result = append(result, html[contentStart:end-(len("</div>"))])
		pos = end
	}

	return result
}

func splitByTag(html, openTag, tag string) []string {
	var result []string
	closeTag := fmt.Sprintf("</%s>", tag)

	pos := 0
	for {
		start := strings.Index(html[pos:], openTag)
		if start < 0 {
			break
		}
		start += pos

		contentStart := start + len(openTag)
		depth := 0
		end := -1
		for i := contentStart; i < len(html); {
			if html[i] == '<' {
				if i+len(closeTag) <= len(html) && html[i:i+len(closeTag)] == closeTag {
					if depth == 0 {
						end = i + len(closeTag)
						break
					}
					depth--
					i += len(closeTag)
					continue
				}
				if (i+len(openTag) <= len(html) && html[i:i+len(openTag)] == openTag) ||
					(html[i:i+5] == "<div " && tag == "div") ||
					(html[i:i+6] == "<span " && tag == "span") {
					depth++
				}
			}
			i++
		}

		if end < 0 {
			result = append(result, html[contentStart:])
			break
		}

		result = append(result, html[contentStart:end-len(closeTag)])
		pos = end
	}

	return result
}

func extractUntilSpanClose(s string) string {
	depth := 0
	for i := 0; i < len(s); {
		if i+6 < len(s) && s[i:i+7] == "</span>" {
			if depth == 0 {
				return s[:i]
			}
			depth--
			i += 7
			continue
		}
		if s[i] == '<' && (strings.HasPrefix(s[i:], "<span ") || strings.HasPrefix(s[i:], "<span>")) {
			depth++
		}
		i++
	}
	return s
}

func cleanText(s string) string {
	s = stripTags.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}

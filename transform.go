package main

import (
	"strconv"
	"strings"
	"unicode"
)

const punctChars = ".,!?:;"

type markerInfo struct {
	kind  string
	count int
	ok    bool
}

func isPunctRun(tok string) bool {
	if tok == "" {
		return false
	}
	for _, r := range tok {
		if !strings.ContainsRune(punctChars, r) {
			return false
		}
	}
	return true
}

func isTargetWord(tok string) bool {
	if tok == "'" || isPunctRun(tok) {
		return false
	}
	for _, r := range tok {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// tokenizeLine découpe une ligne en conservant les marqueurs "(up, 2)",
// les groupes de ponctuation "...", "!!", et les apostrophes internes "It's".
func tokenizeLine(line string) []string {
	runes := []rune(line)
	var tokens []string
	var buf strings.Builder
	inMarker := false

	flush := func() {
		if buf.Len() > 0 {
			tokens = append(tokens, buf.String())
			buf.Reset()
		}
	}

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if inMarker {
			buf.WriteRune(r)
			if r == ')' {
				inMarker = false
				flush()
			}
			continue
		}

		// Début potentiel d'un marqueur isolé
		if r == '(' && buf.Len() == 0 {
			inMarker = true
			buf.WriteRune(r)
			continue
		}

		if unicode.IsSpace(r) {
			flush()
			continue
		}

		if strings.ContainsRune(punctChars, r) {
			flush()
			start := i
			for i+1 < len(runes) && strings.ContainsRune(punctChars, runes[i+1]) {
				i++
			}
			tokens = append(tokens, string(runes[start:i+1]))
			continue
		}

		if r == '\'' {
			prevIsAlnum := i > 0 && (unicode.IsLetter(runes[i-1]) || unicode.IsDigit(runes[i-1]))
			nextIsAlnum := i+1 < len(runes) && (unicode.IsLetter(runes[i+1]) || unicode.IsDigit(runes[i+1]))
			if prevIsAlnum && nextIsAlnum {
				buf.WriteRune(r)
				continue
			}
			flush()
			tokens = append(tokens, "'")
			continue
		}

		buf.WriteRune(r)
	}

	flush()
	return tokens
}

func parseMarker(tok string) markerInfo {
	if !strings.HasPrefix(tok, "(") || !strings.HasSuffix(tok, ")") {
		return markerInfo{}
	}
	inner := strings.TrimSpace(tok[1 : len(tok)-1])
	parts := strings.Split(inner, ",")

	kind := strings.TrimSpace(parts[0])
	switch kind {
	case "hex", "bin", "up", "low", "cap":
	default:
		return markerInfo{}
	}

	if len(parts) == 1 {
		return markerInfo{kind: kind, count: 1, ok: true}
	}
	if len(parts) == 2 && (kind == "up" || kind == "low" || kind == "cap") {
		n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || n <= 0 {
			return markerInfo{}
		}
		return markerInfo{kind: kind, count: n, ok: true}
	}
	return markerInfo{}
}

func capitalizeWord(word string) string {
	if word == "" {
		return word
	}
	runes := []rune(strings.ToLower(word))
	for i, r := range runes {
		if unicode.IsLetter(r) {
			runes[i] = unicode.ToUpper(r)
			break
		}
	}
	return string(runes)
}

func transformToken(kind, tok string) string {
	switch kind {
	case "hex":
		val, err := strconv.ParseInt(tok, 16, 64)
		if err != nil {
			return tok
		}
		return strconv.FormatInt(val, 10)
	case "bin":
		val, err := strconv.ParseInt(tok, 2, 64)
		if err != nil {
			return tok
		}
		return strconv.FormatInt(val, 10)
	case "up":
		return strings.ToUpper(tok)
	case "low":
		return strings.ToLower(tok)
	case "cap":
		return capitalizeWord(tok)
	default:
		return tok
	}
}

// Étape 1 : marqueurs de gauche à droite.
func applyMarkers(tokens []string) []string {
	var out []string
	for _, tok := range tokens {
		m := parseMarker(tok)
		if !m.ok {
			out = append(out, tok)
			continue
		}

		remaining := m.count
		for i := len(out) - 1; i >= 0 && remaining > 0; i-- {
			if m.kind == "hex" || m.kind == "bin" {
				if isPunctRun(out[i]) || out[i] == "'" {
					continue
				}
				out[i] = transformToken(m.kind, out[i])
				remaining--
				continue
			}
			if isTargetWord(out[i]) {
				out[i] = transformToken(m.kind, out[i])
				remaining--
			}
		}
	}
	return out
}

// Étape 2 : colle les groupes de ponctuation au token précédent.
func applyPunctuation(tokens []string) []string {
	var out []string
	for _, tok := range tokens {
		if isPunctRun(tok) && len(out) > 0 {
			out[len(out)-1] += tok
			continue
		}
		out = append(out, tok)
	}
	return out
}

func startsWithVowelOrH(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) {
			low := unicode.ToLower(r)
			return low == 'a' || low == 'e' || low == 'i' || low == 'o' || low == 'u' || low == 'h'
		}
	}
	return false
}

// Étape 3 : a / A -> an / An.
func applyArticles(tokens []string) []string {
	out := make([]string, len(tokens))
	copy(out, tokens)

	for i := 0; i < len(out); i++ {
		if out[i] != "a" && out[i] != "A" {
			continue
		}
		nextIdx := i + 1
		for nextIdx < len(out) && out[nextIdx] == "'" {
			nextIdx++
		}
		if nextIdx >= len(out) {
			continue
		}
		if startsWithVowelOrH(out[nextIdx]) {
			if out[i] == "A" {
				out[i] = "An"
			} else {
				out[i] = "an"
			}
		}
	}
	return out
}

// Étape 4 : guillemets simples par paires, collés vers l'intérieur.
func applyQuotes(tokens []string) string {
	var quoteIndices []int
	for i, tok := range tokens {
		if tok == "'" {
			quoteIndices = append(quoteIndices, i)
		}
	}
	pairCount := len(quoteIndices) / 2
	quoteSet := make(map[int]bool, pairCount*2)
	openSet := make(map[int]bool, pairCount)
	closeSet := make(map[int]bool, pairCount)

	for p := 0; p < pairCount; p++ {
		openIdx := quoteIndices[2*p]
		closeIdx := quoteIndices[2*p+1]
		quoteSet[openIdx] = true
		quoteSet[closeIdx] = true
		openSet[openIdx] = true
		closeSet[closeIdx] = true
	}

	var b strings.Builder
	for i, tok := range tokens {
		if i > 0 {
			prevIsOpenQuote := openSet[i-1]
			currIsCloseQuote := closeSet[i]
			if !prevIsOpenQuote && !currIsCloseQuote {
				b.WriteByte(' ')
			}
		}
		b.WriteString(tok)
		_ = quoteSet[i]
	}
	return b.String()
}

func processLine(line string) string {
	tokens := tokenizeLine(line)
	if len(tokens) == 0 {
		return ""
	}
	tokens = applyMarkers(tokens)
	tokens = applyPunctuation(tokens)
	tokens = applyArticles(tokens)
	return applyQuotes(tokens)
}

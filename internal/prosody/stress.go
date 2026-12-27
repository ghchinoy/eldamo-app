// Package prosody implements deterministic offline metrical phonology
// (syllabification, syllable weight, and primary stress placement) for
// J.R.R. Tolkien's Eldarin languages (Quenya, Sindarin, Primitive Elvish)
// per Appendix E of The Lord of the Rings.
//
// Ported from ~/projects/eldamo-linguistics (phonology/stress.py), which is
// cross-validated against Digital Tolkien Project's `arda` oracle (James Tauber, MIT).
package prosody

import (
	"strings"
	"unicode"
)

// Weight classifies the metrical weight of an Eldarin syllable.
type Weight string

const (
	WeightLight      Weight = "Light"
	WeightHeavy      Weight = "Heavy"
	WeightSuperheavy Weight = "Superheavy"
)

// Syllable represents a segmented syllable with onset, nucleus, coda, and weight.
type Syllable struct {
	Onset       string `json:"onset"`
	Nucleus     string `json:"nucleus"`
	Coda        string `json:"coda"`
	Text        string `json:"text"`
	Weight      Weight `json:"weight"`
	IsDiphthong bool   `json:"is_diphthong"`
	IsStressed  bool   `json:"is_stressed"`
}

// ComponentAnalysis holds prosodic analysis for a single stress domain (simple word or compound component).
type ComponentAnalysis struct {
	Component   string     `json:"component"`
	Syllables   []Syllable `json:"syllables"`
	StressIndex int        `json:"stress_index"`
	Formatted   string     `json:"formatted"`
	IPA         string     `json:"ipa"`
}

// WordAnalysis holds the complete prosodic analysis for a word (including hyphenated compounds).
type WordAnalysis struct {
	Word       string              `json:"word"`
	Lang       string              `json:"lang"`
	LangGroup  string              `json:"lang_group"`
	Supported  bool                `json:"supported"`
	Formatted  string              `json:"formatted"`
	IPA        string              `json:"ipa"`
	Components []ComponentAnalysis `json:"components"`
}

var (
	quenyaVowels    = runeSet("aeiouáéíóúāēīōūäëöü")
	sindarinVowels  = runeSet("aeiouyáéíóúýāēīōūâêîôûŷäëöü")
	primitiveVowels = runeSet("aeiouāēīōūăěĭŏŭ")
	longVowels      = runeSet("áéíóúýāēīōūâêîôûŷ")

	quenyaDiphthongs    = stringSet("ai", "oi", "ui", "au", "eu", "iu")
	sindarinDiphthongs  = stringSet("ai", "ei", "ui", "au", "ae", "oe")
	primitiveDiphthongs = stringSet("ai", "ei", "oi", "ui", "au", "eu", "ou")

	universalSingleDigraphs = stringSet("th", "dh", "ch", "ph")
	codaDigraphs            = stringSet("th", "dh", "ch", "ph", "ng")
	unitaryByLang           = map[string]map[string]bool{
		"q": stringSet("qu", "hy", "hw"),
		"s": stringSet("th", "dh", "ch", "ph", "lh", "rh", "hw", "gw", "qu"),
		"p": stringSet("qu", "gw"),
	}
)

func runeSet(s string) map[rune]bool {
	m := make(map[rune]bool, len([]rune(s)))
	for _, r := range s {
		m[r] = true
	}
	return m
}

func stringSet(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, item := range items {
		m[item] = true
	}
	return m
}

// NormalizeLangGroup maps an Eldamo language code (or name) to "q", "s", or "p".
// Returns ("", false) when classical Eldarin Appendix E stress rules do not apply.
func NormalizeLangGroup(lang string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "q", "nq", "mq", "eq", "pq", "quenya", "neo-quenya":
		return "q", true
	case "s", "ns", "n", "on", "en", "sindarin", "neo-sindarin", "noldorin":
		return "s", true
	case "p", "ep", "primitive", "primitive elvish":
		return "p", true
	default:
		return "", false
	}
}

func phoneticParams(lang string) (map[rune]bool, map[string]bool, string, bool) {
	group, ok := NormalizeLangGroup(lang)
	switch group {
	case "q":
		return quenyaVowels, quenyaDiphthongs, "q", true
	case "s":
		return sindarinVowels, sindarinDiphthongs, "s", true
	case "p":
		return primitiveVowels, primitiveDiphthongs, "p", true
	default:
		return sindarinVowels, sindarinDiphthongs, "", ok
	}
}

func isSingleConsonant(cluster string, langGroup string) bool {
	c := strings.ToLower(cluster)
	if universalSingleDigraphs[c] {
		return true
	}
	if set, ok := unitaryByLang[langGroup]; ok {
		return set[c]
	}
	return false
}

func splitConsonantCluster(cluster string, langGroup string) (string, string) {
	runes := []rune(cluster)
	n := len(runes)
	if n == 0 {
		return "", ""
	}
	if n == 1 {
		return "", cluster
	}
	if n == 2 && isSingleConsonant(cluster, langGroup) {
		return "", cluster
	}
	// Preserve leading single-phoneme digraphs in coda (e.g. Caradhras -> ca.radh.ras, Angband -> ang.band).
	if n >= 3 && codaDigraphs[strings.ToLower(string(runes[:2]))] {
		return string(runes[:2]), string(runes[2:])
	}
	// Preserve trailing unitary digraph in onset (e.g. Ecthelion -> ec.the.li.on, Alqualondë -> al.qua.lon.dë).
	if n >= 2 && isSingleConsonant(string(runes[n-2:]), langGroup) {
		return string(runes[:n-2]), string(runes[n-2:])
	}
	return string(runes[:1]), string(runes[1:])
}

func stripEditorialMarks(s string) string {
	var b strings.Builder
	for _, r := range s {
		// Strip Eldamo homonym superscripts, reconstruction marks, and non-letter editorial symbols
		// while retaining internal hyphens so hyphenated compounds split into separate stress domains.
		if strings.ContainsRune("√*?!†^#‽()[]{}.,;:\"'‘’“”¹²³⁴⁵⁶⁷⁸⁹⁰", r) {
			continue
		}
		if unicode.IsDigit(r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// Syllabify segments a single Eldarin word (without compound splitting) into Syllables with weights and stress marked.
func Syllabify(word string, lang string) ([]Syllable, int) {
	vowels, diphthongs, langGroup, _ := phoneticParams(lang)
	if langGroup == "" {
		langGroup = "s"
	}

	cleaned := strings.ToLower(stripEditorialMarks(word))
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	// Pre-process x -> ks for metrical weight (e.g. Helcaraxë -> hel.ca.rak.së)
	cleaned = strings.ReplaceAll(cleaned, "x", "ks")

	runes := []rune(cleaned)
	n := len(runes)
	if n == 0 {
		return nil, -1
	}

	type nucleusSpan struct {
		start       int
		end         int
		text        string
		isDiphthong bool
	}

	var nuclei []nucleusSpan
	for i := 0; i < n; {
		if i+1 < n && runes[i] == 'q' && runes[i+1] == 'u' {
			// Labiovelar digraph 'qu' (/kw/) is a consonant onset, not a vowel nucleus.
			i += 2
			continue
		}
		if i+1 < n {
			pair := string(runes[i : i+2])
			if diphthongs[pair] || (langGroup == "s" && i == n-2 && pair == "aw") {
				nuclei = append(nuclei, nucleusSpan{start: i, end: i + 2, text: pair, isDiphthong: true})
				i += 2
				continue
			}
		}
		if vowels[runes[i]] {
			nuclei = append(nuclei, nucleusSpan{start: i, end: i + 1, text: string(runes[i]), isDiphthong: false})
			i++
			continue
		}
		i++
	}

	if len(nuclei) == 0 {
		syl := Syllable{Onset: cleaned, Text: cleaned, Weight: WeightLight, IsStressed: true}
		return []Syllable{syl}, 0
	}

	onsets := make([]string, len(nuclei))
	codas := make([]string, len(nuclei))
	onsets[0] = string(runes[:nuclei[0].start])
	codas[len(nuclei)-1] = string(runes[nuclei[len(nuclei)-1].end:])

	for idx := 0; idx < len(nuclei)-1; idx++ {
		cluster := string(runes[nuclei[idx].end:nuclei[idx+1].start])
		codaCurr, onsetNext := splitConsonantCluster(cluster, langGroup)
		codas[idx] = codaCurr
		onsets[idx+1] = onsetNext
	}

	syllables := make([]Syllable, len(nuclei))
	for idx, nuc := range nuclei {
		syl := Syllable{
			Onset:       onsets[idx],
			Nucleus:     nuc.text,
			Coda:        codas[idx],
			Text:        onsets[idx] + nuc.text + codas[idx],
			IsDiphthong: nuc.isDiphthong,
		}
		syl.Weight = CalculateWeight(syl)
		syllables[idx] = syl
	}

	stressIdx := DetermineStressIndex(syllables)
	if stressIdx >= 0 && stressIdx < len(syllables) {
		syllables[stressIdx].IsStressed = true
	}
	return syllables, stressIdx
}

// CalculateWeight returns Light, Heavy, or Superheavy for a segmented syllable.
func CalculateWeight(syl Syllable) Weight {
	if syl.Nucleus == "" {
		return WeightLight
	}
	isLong := false
	for _, r := range syl.Nucleus {
		if longVowels[r] {
			isLong = true
			break
		}
	}
	hasCoda := len(syl.Coda) > 0
	switch {
	case (isLong || syl.IsDiphthong) && hasCoda:
		return WeightSuperheavy
	case isLong || syl.IsDiphthong || hasCoda:
		return WeightHeavy
	default:
		return WeightLight
	}
}

// DetermineStressIndex applies Tolkien Appendix E (classical Latin-like) stress placement.
func DetermineStressIndex(syllables []Syllable) int {
	n := len(syllables)
	if n == 0 {
		return -1
	}
	if n <= 2 {
		return 0
	}
	penultIdx := n - 2
	w := syllables[penultIdx].Weight
	if w == WeightHeavy || w == WeightSuperheavy {
		return penultIdx
	}
	return n - 3
}

func formatStressed(syllables []Syllable, stressIdx int, sep string) string {
	parts := make([]string, len(syllables))
	for i, s := range syllables {
		if i == stressIdx {
			parts[i] = strings.ToUpper(s.Text)
		} else {
			parts[i] = strings.ToLower(s.Text)
		}
	}
	return strings.Join(parts, sep)
}

func formatIPA(syllables []Syllable, stressIdx int) string {
	parts := make([]string, len(syllables))
	for i, s := range syllables {
		if i == stressIdx {
			parts[i] = "ˈ" + s.Text
		} else {
			parts[i] = s.Text
		}
	}
	return strings.Join(parts, ".")
}

// AnalyzeWord analyzes a single Eldarin word (splitting internal hyphens into independent stress domains).
func AnalyzeWord(word string, lang string) WordAnalysis {
	group, supported := NormalizeLangGroup(lang)
	res := WordAnalysis{
		Word:      strings.TrimSpace(word),
		Lang:      strings.TrimSpace(lang),
		LangGroup: group,
		Supported: supported,
	}
	if !supported {
		return res
	}

	cleaned := strings.Trim(stripEditorialMarks(word), "-")
	if cleaned == "" {
		res.Supported = false
		return res
	}

	rawParts := strings.Split(cleaned, "-")
	var parts []string
	for _, p := range rawParts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	if len(parts) == 0 {
		res.Supported = false
		return res
	}

	formattedParts := make([]string, 0, len(parts))
	ipaParts := make([]string, 0, len(parts))
	for _, part := range parts {
		syls, stressIdx := Syllabify(part, lang)
		if len(syls) == 0 {
			continue
		}
		fmtDot := formatStressed(syls, stressIdx, "·")
		ipa := formatIPA(syls, stressIdx)
		res.Components = append(res.Components, ComponentAnalysis{
			Component:   part,
			Syllables:   syls,
			StressIndex: stressIdx,
			Formatted:   fmtDot,
			IPA:         ipa,
		})
		formattedParts = append(formattedParts, fmtDot)
		ipaParts = append(ipaParts, ipa)
	}
	if len(res.Components) == 0 {
		res.Supported = false
		return res
	}

	res.Formatted = strings.Join(formattedParts, "-")
	res.IPA = strings.Join(ipaParts, "-")
	return res
}

// AnalyzePhrase analyzes each whitespace-delimited token in an Eldarin word or phrase.
func AnalyzePhrase(text string, lang string) []WordAnalysis {
	if _, ok := NormalizeLangGroup(lang); !ok {
		return nil
	}
	fields := strings.Fields(strings.TrimSpace(text))
	if len(fields) == 0 {
		return nil
	}
	out := make([]WordAnalysis, 0, len(fields))
	for _, tok := range fields {
		a := AnalyzeWord(tok, lang)
		if a.Supported && len(a.Components) > 0 {
			out = append(out, a)
		}
	}
	return out
}

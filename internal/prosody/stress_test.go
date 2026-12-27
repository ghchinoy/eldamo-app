package prosody

import (
	"reflect"
	"testing"
)

func syllableTexts(syls []Syllable) []string {
	out := make([]string, len(syls))
	for i, s := range syls {
		out[i] = s.Text
	}
	return out
}

func syllableWeights(syls []Syllable) []Weight {
	out := make([]Weight, len(syls))
	for i, s := range syls {
		out[i] = s.Weight
	}
	return out
}

func TestCoreEldarinSyllabificationAndStress(t *testing.T) {
	tests := []struct {
		name        string
		word        string
		lang        string
		wantSyls    []string
		wantWeights []Weight
		wantStress  int
	}{
		{
			name:        "Quenya Eldamar",
			word:        "Eldamar",
			lang:        "q",
			wantSyls:    []string{"el", "da", "mar"},
			wantWeights: []Weight{WeightHeavy, WeightLight, WeightHeavy},
			wantStress:  0,
		},
		{
			name:        "Quenya Apanónar",
			word:        "Apanónar",
			lang:        "q",
			wantSyls:    []string{"a", "pa", "nó", "nar"},
			wantWeights: []Weight{WeightLight, WeightLight, WeightHeavy, WeightHeavy},
			wantStress:  2,
		},
		{
			name:        "Sindarin Imladris (medial dr closes penult)",
			word:        "Imladris",
			lang:        "s",
			wantSyls:    []string{"im", "lad", "ris"},
			wantWeights: []Weight{WeightHeavy, WeightHeavy, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Sindarin Caradhras (dhr preserves dh coda)",
			word:        "Caradhras",
			lang:        "s",
			wantSyls:    []string{"ca", "radh", "ras"},
			wantWeights: []Weight{WeightLight, WeightHeavy, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Sindarin Galadriel",
			word:        "Galadriel",
			lang:        "s",
			wantSyls:    []string{"ga", "lad", "ri", "el"},
			wantWeights: []Weight{WeightLight, WeightHeavy, WeightLight, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Sindarin Bragollach (initial br intact)",
			word:        "Bragollach",
			lang:        "s",
			wantSyls:    []string{"bra", "gol", "lach"},
			wantWeights: []Weight{WeightLight, WeightHeavy, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Quenya Hyarmentir (unitary hy onset)",
			word:        "Hyarmentir",
			lang:        "q",
			wantSyls:    []string{"hyar", "men", "tir"},
			wantWeights: []Weight{WeightHeavy, WeightHeavy, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Quenya Ahyarmen (medial hy unitary onset)",
			word:        "Ahyarmen",
			lang:        "q",
			wantSyls:    []string{"a", "hyar", "men"},
			wantWeights: []Weight{WeightLight, WeightHeavy, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Quenya Valaina (heavy diphthong penult)",
			word:        "Valaina",
			lang:        "q",
			wantSyls:    []string{"va", "lai", "na"},
			wantWeights: []Weight{WeightLight, WeightHeavy, WeightLight},
			wantStress:  1,
		},
		{
			name:        "Sindarin Faelivrin",
			word:        "Faelivrin",
			lang:        "s",
			wantSyls:    []string{"fae", "liv", "rin"},
			wantWeights: []Weight{WeightHeavy, WeightHeavy, WeightHeavy},
			wantStress:  1,
		},
		{
			name:        "Quenya Helcaraxë (x -> ks)",
			word:        "Helcaraxë",
			lang:        "q",
			wantSyls:    []string{"hel", "ca", "rak", "së"},
			wantWeights: []Weight{WeightHeavy, WeightLight, WeightHeavy, WeightLight},
			wantStress:  2,
		},
		{
			name:        "Sindarin Araw (word-final aw diphthong)",
			word:        "Araw",
			lang:        "s",
			wantSyls:    []string{"a", "raw"},
			wantWeights: []Weight{WeightLight, WeightHeavy},
			wantStress:  0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			syls, stressIdx := Syllabify(tc.word, tc.lang)
			if got := syllableTexts(syls); !reflect.DeepEqual(got, tc.wantSyls) {
				t.Errorf("syllables(%q, %q) = %v, want %v", tc.word, tc.lang, got, tc.wantSyls)
			}
			if got := syllableWeights(syls); !reflect.DeepEqual(got, tc.wantWeights) {
				t.Errorf("weights(%q, %q) = %v, want %v", tc.word, tc.lang, got, tc.wantWeights)
			}
			if stressIdx != tc.wantStress {
				t.Errorf("stress(%q, %q) = %d, want %d", tc.word, tc.lang, stressIdx, tc.wantStress)
			}
		})
	}
}

func TestLanguageSpecificDiphthongsAndHiatus(t *testing.T) {
	// Belegaer: Sindarin diphthong 'ae' vs Quenya hiatus 'a.e'
	if got := AnalyzeWord("Belegaer", "s").Formatted; got != "BE·le·gaer" {
		t.Errorf("Belegaer (s) = %q, want BE·le·gaer", got)
	}
	if got := AnalyzeWord("Belegaer", "q").Formatted; got != "be·LE·ga·er" {
		t.Errorf("Belegaer (q) = %q, want be·LE·ga·er", got)
	}

	// Oiolossë: Quenya diphthong 'oi' vs Sindarin hiatus 'o.i'
	if got := AnalyzeWord("Oiolossë", "q").Formatted; got != "oi·o·LOS·së" {
		t.Errorf("Oiolossë (q) = %q, want oi·o·LOS·së", got)
	}
	if got := AnalyzeWord("Oiolossë", "s").Formatted; got != "o·i·o·LOS·së" {
		t.Errorf("Oiolossë (s) = %q, want o·i·o·LOS·së", got)
	}
}

func TestHyphenatedCompoundsSeparateStressDomains(t *testing.T) {
	cases := []struct {
		word string
		lang string
		want string
	}{
		{"Barad-dûr", "s", "BA·rad-DÛR"},
		{"Dol-guldur", "s", "DOL-GUL·dur"},
		{"Minas-tirith", "s", "MI·nas-TI·rith"},
		{"Ambar-metta", "q", "AM·bar-MET·ta"},
		{"*ar(a)-", "s", "A·ra"},
		{"gorn¹", "s", "GORN"},
	}
	for _, tc := range cases {
		got := AnalyzeWord(tc.word, tc.lang).Formatted
		if got != tc.want {
			t.Errorf("AnalyzeWord(%q, %q).Formatted = %q, want %q", tc.word, tc.lang, got, tc.want)
		}
	}
}

// TestArdaOracleCanonicalCorpus verifies syllable count and primary stress index
// against the 40-word canonical corpus cross-validated with Digital Tolkien's `arda` oracle.
func TestArdaOracleCanonicalCorpus(t *testing.T) {
	corpus := []struct {
		word       string
		lang       string
		wantCount  int
		wantStress int
	}{
		{"Isildur", "q", 3, 1},
		{"Aulë", "q", 2, 0},
		{"Eärendil", "q", 4, 2},
		{"Eressëa", "q", 4, 1},
		{"Elrond", "s", 2, 0},
		{"Aragorn", "s", 3, 0},
		{"Tinúviel", "s", 4, 1},
		{"Thingol", "s", 2, 0},
		{"Foalókë", "q", 4, 2},
		{"Ringló", "s", 2, 0},
		{"Angband", "s", 2, 0},
		{"Angmar", "s", 2, 0},
		{"Glorfindel", "s", 3, 1},
		{"Glaurung", "s", 2, 0},
		{"Caradhras", "s", 3, 1},
		{"Orome", "q", 3, 0},
		{"Fëanor", "q", 3, 0},
		{"Ancalima", "q", 4, 1},
		{"Elentári", "q", 4, 2},
		{"Denethor", "s", 3, 0},
		{"Periannath", "s", 4, 2},
		{"Ecthelion", "s", 4, 1},
		{"Pelargir", "s", 3, 1},
		{"silivren", "s", 3, 1},
		{"andúne", "q", 3, 1},
		{"dûn", "s", 1, 0},
		{"Udûn", "s", 2, 0},
		{"Gondolîn", "s", 3, 0},
		{"Mîriel", "s", 3, 0},
		{"Bragollach", "s", 3, 1},
		{"Thranduil", "s", 2, 0},
		{"Lhongant", "s", 2, 0},
		{"Rhovanion", "s", 4, 1},
		{"Fladrif", "s", 2, 0},
		{"Galadriel", "s", 4, 1},
		{"Imladris", "s", 3, 1},
		{"Quenta", "q", 2, 0},
		{"Valaquenta", "q", 4, 2},
		{"Alqualondë", "q", 4, 2},
		{"Valaina", "q", 3, 1},
	}

	for _, tc := range corpus {
		syls, stressIdx := Syllabify(tc.word, tc.lang)
		if len(syls) != tc.wantCount || stressIdx != tc.wantStress {
			t.Errorf("%s (%s): got count=%d stress=%d (%v), want count=%d stress=%d",
				tc.word, tc.lang, len(syls), stressIdx, syllableTexts(syls), tc.wantCount, tc.wantStress)
		}
	}
}

func TestAnalyzePhraseAndUnsupportedLanguages(t *testing.T) {
	phrase := AnalyzePhrase("Elen síla lúmenn' omentielvo", "q")
	if len(phrase) != 4 {
		t.Fatalf("len(phrase) = %d, want 4", len(phrase))
	}
	if phrase[0].Formatted != "E·len" || phrase[1].Formatted != "SÍ·la" || phrase[3].Formatted != "o·men·ti·EL·vo" {
		t.Errorf("unexpected phrase prosody: %+v", phrase)
	}

	if res := AnalyzeWord("Ash nazg", "bs"); res.Supported {
		t.Errorf("expected Black Speech to return Supported=false")
	}
	if res := AnalyzePhrase("The Lord of the Rings", "english"); len(res) != 0 {
		t.Errorf("expected English phrase to return nil/empty, got %+v", res)
	}
	// Eldamo code "en" is Early Noldorin (supported under Sindarin/Noldorin group).
	if res := AnalyzeWord("caras", "en"); !res.Supported || res.Formatted != "CA·ras" {
		t.Errorf("expected Early Noldorin ('en') to be supported, got %+v", res)
	}
}

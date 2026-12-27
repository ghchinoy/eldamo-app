package db

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"strconv"
	"strings"
)

var xmlHTMLTagRe = regexp.MustCompile(`<[^>]+>`)

func stripXMLHTML(raw string) string {
	if raw == "" {
		return ""
	}
	return strings.Join(strings.Fields(xmlHTMLTagRe.ReplaceAllString(raw, " ")), " ")
}

// SourceDefinition holds bibliographic metadata parsed from a top-level <source> tag in eldamo-data.xml.
type SourceDefinition struct {
	Prefix     string `json:"prefix"`
	Name       string `json:"name"`
	SourceType string `json:"source_type,omitempty"`
	Cite       string `json:"cite,omitempty"`
	NotesClean string `json:"notes_clean,omitempty"`
	EldamoURL  string `json:"eldamo_url,omitempty"`
}

// WordElementRecord is a raw <element> morpheme child parsed directly under a <word> in eldamo-data.xml.
type WordElementRecord struct {
	PageID      int64
	ElementV    string
	ElementLang string
	Form        string
	Mark        string
	Position    int
}

// WordInflectionRecord is a raw <inflect> paradigm attestation parsed under a <ref> in eldamo-data.xml.
type WordInflectionRecord struct {
	PageID    int64
	Form      string
	SurfaceV  string
	RefSource string
	Gloss     string
	Variant   string
}

// WordRelationRecord is a comparative/stratigraphic cross-link (<deprecated>, <combine>, <related>, <see>)
// parsed directly under a <word> in eldamo-data.xml.
type WordRelationRecord struct {
	PageID     int64
	RelType    string
	TargetV    string
	TargetLang string
	Mark       string
}

// WordCognateRecord is a <cognate l="..." v="..." /> link with language code preserved.
type WordCognateRecord struct {
	PageID      int64
	CognateV    string
	CognateLang string
	RefSource   string
}

type xmlWordFrame struct {
	pageID     int64
	lang       string
	elementPos int
}

type xmlRefFrame struct {
	source string
	v      string
	gloss  string
}

// ParseMorphologyXML extracts direct <word><element> compound breakdowns and
// <word><ref><inflect> attested inflection forms from Paul Strack's eldamo-data.xml.
func ParseMorphologyXML(xmlData []byte) ([]WordElementRecord, []WordInflectionRecord, error) {
	elems, infs, _, _, err := ParseLinguisticRelationsXML(xmlData)
	return elems, infs, err
}

// ParseLinguisticRelationsXML extracts direct <word><element>, <word><ref><inflect>,
// comparative cross-links (<deprecated>, <combine>, <related>, <see>), and language-tagged
// <cognate> records from eldamo-data.xml using a true nesting stack.
func ParseLinguisticRelationsXML(xmlData []byte) (
	[]WordElementRecord,
	[]WordInflectionRecord,
	[]WordRelationRecord,
	[]WordCognateRecord,
	error,
) {
	dec := xml.NewDecoder(bytes.NewReader(xmlData))

	var wordStack []xmlWordFrame
	var refStack []xmlRefFrame
	var elements []WordElementRecord
	var inflections []WordInflectionRecord
	var relations []WordRelationRecord
	var cognates []WordCognateRecord

	type inflectKey struct {
		pageID    int64
		form      string
		surfaceV  string
		refSource string
	}
	seenInflect := make(map[inflectKey]struct{}, 16384)
	type relKey struct {
		pageID     int64
		relType    string
		targetV    string
		targetLang string
	}
	seenRel := make(map[relKey]struct{}, 16384)
	type cogKey struct {
		pageID      int64
		cognateV    string
		cognateLang string
	}
	seenCog := make(map[cogKey]struct{}, 4096)

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, nil, nil, err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "word":
				var pid int64
				var lang string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "page-id":
						pid, _ = strconv.ParseInt(strings.TrimSpace(a.Value), 10, 64)
					case "l":
						lang = strings.TrimSpace(a.Value)
					}
				}
				wordStack = append(wordStack, xmlWordFrame{pageID: pid, lang: lang})

			case "ref":
				var src, v, gloss string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "source":
						src = strings.TrimSpace(a.Value)
					case "v":
						v = strings.TrimSpace(a.Value)
					case "gloss":
						gloss = strings.TrimSpace(a.Value)
					}
				}
				refStack = append(refStack, xmlRefFrame{source: src, v: v, gloss: gloss})

			case "element":
				// Only ingest direct <word><element> compound breakdowns (not <ref><element>).
				if len(wordStack) == 0 || len(refStack) > 0 {
					continue
				}
				cur := &wordStack[len(wordStack)-1]
				if cur.pageID <= 0 {
					continue
				}
				var elV, elLang, form, mark string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "v":
						elV = strings.TrimSpace(a.Value)
					case "l":
						elLang = strings.TrimSpace(a.Value)
					case "form":
						form = strings.TrimSpace(a.Value)
					case "mark":
						mark = strings.TrimSpace(a.Value)
					}
				}
				if elV == "" {
					continue
				}
				if elLang == "" {
					elLang = cur.lang
				}
				elements = append(elements, WordElementRecord{
					PageID:      cur.pageID,
					ElementV:    elV,
					ElementLang: elLang,
					Form:        form,
					Mark:        mark,
					Position:    cur.elementPos,
				})
				cur.elementPos++

			case "inflect":
				if len(wordStack) == 0 || len(refStack) == 0 {
					continue
				}
				curWord := wordStack[len(wordStack)-1]
				if curWord.pageID <= 0 {
					continue
				}
				curRef := refStack[len(refStack)-1]
				var form, surfaceV, src, variant string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "form":
						form = strings.TrimSpace(a.Value)
					case "v":
						surfaceV = strings.TrimSpace(a.Value)
					case "source":
						src = strings.TrimSpace(a.Value)
					case "variant":
						variant = strings.TrimSpace(a.Value)
					}
				}
				if form == "" {
					continue
				}
				if surfaceV == "" {
					surfaceV = curRef.v
				}
				if surfaceV == "" {
					continue
				}
				if src == "" {
					src = curRef.source
				}
				key := inflectKey{
					pageID:    curWord.pageID,
					form:      form,
					surfaceV:  surfaceV,
					refSource: src,
				}
				if _, dup := seenInflect[key]; dup {
					continue
				}
				seenInflect[key] = struct{}{}
				inflections = append(inflections, WordInflectionRecord{
					PageID:    curWord.pageID,
					Form:      form,
					SurfaceV:  surfaceV,
					RefSource: src,
					Gloss:     curRef.gloss,
					Variant:   variant,
				})

			case "deprecated", "combine", "related", "see":
				if len(wordStack) == 0 || len(refStack) > 0 {
					continue
				}
				curWord := wordStack[len(wordStack)-1]
				if curWord.pageID <= 0 {
					continue
				}
				var targetV, targetLang, mark string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "v":
						targetV = strings.TrimSpace(a.Value)
					case "l":
						targetLang = strings.TrimSpace(a.Value)
					case "mark":
						mark = strings.TrimSpace(a.Value)
					}
				}
				if targetV == "" {
					continue
				}
				if targetLang == "" {
					targetLang = curWord.lang
				}
				rk := relKey{
					pageID:     curWord.pageID,
					relType:    t.Name.Local,
					targetV:    targetV,
					targetLang: targetLang,
				}
				if _, dup := seenRel[rk]; dup {
					continue
				}
				seenRel[rk] = struct{}{}
				relations = append(relations, WordRelationRecord{
					PageID:     curWord.pageID,
					RelType:    t.Name.Local,
					TargetV:    targetV,
					TargetLang: targetLang,
					Mark:       mark,
				})

			case "cognate":
				if len(wordStack) == 0 {
					continue
				}
				curWord := wordStack[len(wordStack)-1]
				if curWord.pageID <= 0 {
					continue
				}
				var cogV, cogLang, refSrc string
				if len(refStack) > 0 {
					refSrc = refStack[len(refStack)-1].source
				}
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "v":
						cogV = strings.TrimSpace(a.Value)
					case "l":
						cogLang = strings.TrimSpace(a.Value)
					case "source":
						if refSrc == "" {
							refSrc = strings.TrimSpace(a.Value)
						}
					}
				}
				if cogV == "" {
					continue
				}
				ck := cogKey{pageID: curWord.pageID, cognateV: cogV, cognateLang: cogLang}
				if _, dup := seenCog[ck]; dup {
					continue
				}
				seenCog[ck] = struct{}{}
				cognates = append(cognates, WordCognateRecord{
					PageID:      curWord.pageID,
					CognateV:    cogV,
					CognateLang: cogLang,
					RefSource:   refSrc,
				})
			}

		case xml.EndElement:
			switch t.Name.Local {
			case "word":
				if len(wordStack) > 0 {
					wordStack = wordStack[:len(wordStack)-1]
				}
			case "ref":
				if len(refStack) > 0 {
					refStack = refStack[:len(refStack)-1]
				}
			}
		}
	}

	return elements, inflections, relations, cognates, nil
}

// ParseSourcesXML extracts all top-level <source prefix="..." name="..." type="..."> definitions
// (including cleaned <cite> and <notes> text) from eldamo-data.xml.
func ParseSourcesXML(xmlData []byte) ([]SourceDefinition, error) {
	dec := xml.NewDecoder(bytes.NewReader(xmlData))
	var sources []SourceDefinition
	seen := make(map[string]bool, 200)

	var current *SourceDefinition
	var activeChild string
	var textBuf strings.Builder

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "source":
				var src SourceDefinition
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "prefix":
						src.Prefix = strings.TrimSpace(a.Value)
					case "name":
						src.Name = strings.TrimSpace(a.Value)
					case "type":
						src.SourceType = strings.TrimSpace(a.Value)
					}
				}
				if src.Prefix != "" {
					src.EldamoURL = "https://eldamo.org/content/references/ref-" + src.Prefix + ".html"
					current = &src
				}
			case "cite", "notes":
				if current != nil {
					activeChild = t.Name.Local
					textBuf.Reset()
				}
			}

		case xml.CharData:
			if current != nil && activeChild != "" {
				textBuf.Write(t)
			}

		case xml.EndElement:
			switch t.Name.Local {
			case "cite":
				if current != nil && activeChild == "cite" {
					current.Cite = stripXMLHTML(textBuf.String())
					activeChild = ""
				}
			case "notes":
				if current != nil && activeChild == "notes" {
					current.NotesClean = stripXMLHTML(textBuf.String())
					activeChild = ""
				}
			case "source":
				if current != nil && current.Prefix != "" && !seen[current.Prefix] {
					seen[current.Prefix] = true
					sources = append(sources, *current)
				}
				current = nil
				activeChild = ""
			}
		}
	}

	return sources, nil
}

export type LinguisticTopicId =
  | "prosody"
  | "compound-elements"
  | "used-in-compounds"
  | "inflections"
  | "sound-laws"
  | "derivations"
  | "cognates"
  | "relations"
  | "stratigraphy"
  | "attestations"
  | "citations";

export interface LinguisticConceptGuide {
  id: LinguisticTopicId;
  title: string;
  whatItIs: string;
  howToUse: string;
  example: string;
  guideUrl?: string;
}

const DOCS_BASE = "https://www.mithlond.com/apps/mithlond-reader/docs";

function docsUrl(path: string, topic: LinguisticTopicId, hash = ""): string {
  const utm = `utm_source=eldamo-desktop&utm_medium=concept-hint&utm_content=${encodeURIComponent(topic)}`;
  return `${DOCS_BASE}${path}?${utm}${hash ? `#${hash}` : ""}`;
}

export const LINGUISTIC_CONCEPTS: Record<LinguisticTopicId, LinguisticConceptGuide> = {
  prosody: {
    id: "prosody",
    title: "Syllables, Weight & Stress (Prosody)",
    whatItIs:
      "How Quenya and Sindarin words divide into syllables and which syllable carries primary spoken stress under Tolkien’s Appendix E rules.",
    howToUse:
      "Read the CAPITALIZED syllable with primary emphasis. In 3+ syllable words, a Heavy second-to-last syllable (long vowel, diphthong, or closing consonant) attracts stress; otherwise stress falls one syllable earlier.",
    example:
      'Quenya EL·da·mar stresses the first syllable (penultimate "da" is Light), while Sindarin im·LAD·ris stresses "lad" (Heavy closed syllable).',
    guideUrl: docsUrl("/linguistics/prosody-stress/", "prosody"),
  },
  "compound-elements": {
    id: "compound-elements",
    title: "Compound Elements (Morphology)",
    whatItIs:
      "How Tolkien built longer Elvish names and words by joining shorter meaningful pieces (roots, prefixes, and suffixes).",
    howToUse:
      "Click any element chip to jump straight to its root entry and see how each piece contributes to the whole word.",
    example: 'Sindarin Aragorn = ar(a)- ("noble") + gorn¹ ("revered / valour").',
    guideUrl: docsUrl("/linguistics/morphology-compounds/", "compound-elements", "compound-elements"),
  },
  "used-in-compounds": {
    id: "used-in-compounds",
    title: "Used in Compounds (Reverse Morpheme Lookup)",
    whatItIs:
      "Every attested compound word, personal name, or place-name in Eldamo that incorporates this word as a building block.",
    howToUse:
      "Use this to discover recurring naming patterns across Middle-earth or check how Tolkien combined this stem in real compounds.",
    example: 'Quenya elen ("star") appears inside Elenna, Elenwë, and Elendil.',
    guideUrl: docsUrl("/linguistics/morphology-compounds/", "used-in-compounds", "used-in-compounds"),
  },
  inflections: {
    id: "inflections",
    title: "Attested Inflections (Paradigms)",
    whatItIs:
      "Grammatical variations of a word — such as plurals, verb tenses, or noun cases (genitive, dative, allative) — directly attested in Tolkien’s texts.",
    howToUse:
      "Compare the grammatical label (e.g. plural, past) with the attested surface form and manuscript source before composing new phrases.",
    example: 'Quenya elen ("star") inflects to eleni (plural "stars") and elenna (allative "starwards").',
    guideUrl: docsUrl("/linguistics/morphology-compounds/", "inflections", "attested-inflections"),
  },
  "sound-laws": {
    id: "sound-laws",
    title: "Diachronic Sound Laws (Historical Phonology)",
    whatItIs:
      "Regular historical sound-change rules explaining how ancestral Primitive Elvish sounds systematically shifted over millennia into Quenya, Sindarin, Telerin, and Adûnaic.",
    howToUse:
      "Click any sound-law badge on an entry to read Paul Strack’s rule notes, or use the Sound-Law Explorer in Concordance to browse every attested word demonstrating a sound change.",
    example: 'Quenya [ae] → [ē] shifts earlier maena to mēna; Sindarin final vowel shortening turns Primitive *arān into aran.',
    guideUrl: docsUrl("/linguistics/sound-laws-cognates/", "sound-laws", "diachronic-sound-laws"),
  },
  derivations: {
    id: "derivations",
    title: "Etymological Derivations",
    whatItIs:
      "The historical lineage of a word, tracing how an ancestral Primitive Elvish root evolved through sound changes into later languages.",
    howToUse:
      "Follow linked ancestor forms upward to see the shared root behind seemingly different Quenya and Sindarin words.",
    example: 'Primitive *parmā ("skin, bark, book") develops into Quenya parma ("book").',
    guideUrl: docsUrl("/linguistics/sound-laws-cognates/", "derivations", "etymological-derivations"),
  },
  cognates: {
    id: "cognates",
    title: "Cross-Language Cognates",
    whatItIs:
      "Sister words in other Tolkien languages that descend from the exact same ancestral root, like English 'star' and German 'Stern'.",
    howToUse:
      "Click a cognate to compare how Quenya, Sindarin, Telerin, or Noldorin diverged in sound and meaning, or open the Cognate Matrix to compare all dialects side by side.",
    example: 'Quenya elen ("star") is cognate with Sindarin êl ("star").',
    guideUrl: docsUrl("/linguistics/sound-laws-cognates/", "cognates", "cross-language-cognates"),
  },
  relations: {
    id: "relations",
    title: "Cross-Period & Editorial Links",
    whatItIs:
      "Links between an entry and earlier conceptual-period drafts (Gnomish, Early Qenya, Noldorin), superseded forms, or closely related entries.",
    howToUse:
      "Use 'combine' and 'deprecated' links to see how Tolkien revised a word between the 1910s, 1930s, and 1950s–70s.",
    example: 'Middle-period Noldorin caras ("city") combines into Late-period Sindarin caras.',
    guideUrl: docsUrl("/linguistics/sound-laws-cognates/", "relations", "cross-period-links"),
  },
  stratigraphy: {
    id: "stratigraphy",
    title: "Conceptual Periods & Reliability Marks",
    whatItIs:
      "Tolkien evolved his languages across three major periods — Early (1910–30: Qenya/Gnomish), Middle (1930–50: Etymologies/Noldorin), and Late (1950–73: LotR Quenya/Sindarin) — while Eldamo also tracks Neo-Elvish (!) and reconstructed (*) forms.",
    howToUse:
      "Filter to 'Late' + 'Attested Tolkien Only' for canonical LotR-era scholarship, or include Neo-Elvish when writing modern Elvish prose.",
    example: "Filtering 'Attested Tolkien Only' hides fan-coined Neo-Elvish (!) and deleted (-) entries.",
    guideUrl: docsUrl("/linguistics/sound-laws-cognates/", "stratigraphy", "conceptual-periods-and-reliability"),
  },
  attestations: {
    id: "attestations",
    title: "Source Attestations",
    whatItIs:
      "Exact citations to published books and linguistic journals (LotR, Silmarillion, PE17–22, Vinyar Tengwar, Letters) where Tolkien wrote this word.",
    howToUse:
      "Hover any source pill for its full bibliographic citation, or click it to explore other words attested in the same work.",
    example: "PE17/67 refers to Parma Eldalamberon issue 17, page 67.",
    guideUrl: docsUrl("/advanced/etymology-concordance/", "attestations", "source-attestations"),
  },
  citations: {
    id: "citations",
    title: "Scholarly Citations & Permalinks",
    whatItIs:
      "Ready-to-paste references crediting Paul Strack’s Eldamo (CC BY 4.0) alongside Tolkien’s underlying book and manuscript page numbers.",
    howToUse:
      "Copy Markdown for notes or forum posts, Plain Text for essays, or BibTeX for academic papers — or open the canonical entry directly on Eldamo.org.",
    example: 'Strack, Paul. Eldamo (v0.8.14), "elen" (q, "star"), citing LotR/0377.3306, PE17/067.',
    guideUrl: docsUrl("/advanced/etymology-concordance/", "citations", "scholarly-citations-and-reference-links"),
  },
};

const LEARNING_MODE_KEY = "eldamo_learning_mode";
export const LEARNING_MODE_EVENT = "eldamo-learning-mode-changed";

export function getLearningMode(): boolean {
  try {
    return localStorage.getItem(LEARNING_MODE_KEY) === "true";
  } catch {
    return false;
  }
}

export function setLearningMode(enabled: boolean): void {
  try {
    localStorage.setItem(LEARNING_MODE_KEY, enabled ? "true" : "false");
  } catch {
    // ignore storage errors in restricted contexts
  }
  window.dispatchEvent(new CustomEvent(LEARNING_MODE_EVENT, { detail: { enabled } }));
}

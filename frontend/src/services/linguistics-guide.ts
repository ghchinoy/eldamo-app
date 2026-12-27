export type LinguisticTopicId =
  | "compound-elements"
  | "used-in-compounds"
  | "inflections"
  | "derivations"
  | "cognates"
  | "attestations";

export interface LinguisticConceptGuide {
  id: LinguisticTopicId;
  title: string;
  whatItIs: string;
  howToUse: string;
  example: string;
  guideUrl?: string;
}

const DOCS_BASE = "https://ghchinoy.github.io/eldamo-app";

export const LINGUISTIC_CONCEPTS: Record<LinguisticTopicId, LinguisticConceptGuide> = {
  "compound-elements": {
    id: "compound-elements",
    title: "Compound Elements (Morphology)",
    whatItIs:
      "How Tolkien built longer Elvish names and words by joining shorter meaningful pieces (roots, prefixes, and suffixes).",
    howToUse:
      "Click any element chip to jump straight to its root entry and see how each piece contributes to the whole word.",
    example: 'Sindarin Aragorn = ar(a)- ("noble") + gorn¹ ("revered / valour").',
    guideUrl: `${DOCS_BASE}/getting-started/reading-entries/`,
  },
  "used-in-compounds": {
    id: "used-in-compounds",
    title: "Used in Compounds (Reverse Morpheme Lookup)",
    whatItIs:
      "Every attested compound word, personal name, or place-name in Eldamo that incorporates this word as a building block.",
    howToUse:
      "Use this to discover recurring naming patterns across Middle-earth or check how Tolkien combined this stem in real compounds.",
    example: 'Quenya elen ("star") appears inside Elenna, Elenwë, and Elendil.',
    guideUrl: `${DOCS_BASE}/advanced/etymology-concordance/`,
  },
  inflections: {
    id: "inflections",
    title: "Attested Inflections (Paradigms)",
    whatItIs:
      "Grammatical variations of a word — such as plurals, verb tenses, or noun cases (genitive, dative, allative) — directly attested in Tolkien’s texts.",
    howToUse:
      "Compare the grammatical label (e.g. plural, past) with the attested surface form and manuscript source before composing new phrases.",
    example: 'Quenya elen ("star") inflects to eleni (plural "stars") and elenna (allative "starwards").',
    guideUrl: `${DOCS_BASE}/getting-started/reading-entries/`,
  },
  derivations: {
    id: "derivations",
    title: "Etymological Derivations",
    whatItIs:
      "The historical lineage of a word, tracing how an ancestral Primitive Elvish root evolved through sound changes into later languages.",
    howToUse:
      "Follow linked ancestor forms upward to see the shared root behind seemingly different Quenya and Sindarin words.",
    example: 'Primitive *parmā ("skin, bark, book") develops into Quenya parma ("book").',
    guideUrl: `${DOCS_BASE}/advanced/etymology-concordance/`,
  },
  cognates: {
    id: "cognates",
    title: "Cross-Language Cognates",
    whatItIs:
      "Sister words in other Tolkien languages that descend from the exact same ancestral root, like English 'star' and German 'Stern'.",
    howToUse:
      "Click a cognate to compare how Quenya, Sindarin, Telerin, or Noldorin diverged in sound and meaning from a shared origin.",
    example: 'Quenya elen ("star") is cognate with Sindarin êl ("star").',
    guideUrl: `${DOCS_BASE}/advanced/etymology-concordance/`,
  },
  attestations: {
    id: "attestations",
    title: "Source Attestations",
    whatItIs:
      "Exact citations to published books and linguistic journals (LotR, Silmarillion, PE17–22, Vinyar Tengwar, Letters) where Tolkien wrote this word.",
    howToUse:
      "Click any source pill (such as PE17 or LotR) to open Concordance and explore other words attested in the same work.",
    example: "PE17/67 refers to Parma Eldalamberon issue 17, page 67.",
    guideUrl: `${DOCS_BASE}/advanced/etymology-concordance/`,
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

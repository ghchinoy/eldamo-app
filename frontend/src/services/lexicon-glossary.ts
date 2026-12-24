const MARK_DESCRIPTIONS: Record<string, string> = {
  "!": "Neologism — community-coined form, not attested in Tolkien's writings",
  "^": "Neo-Elvish — adapted or regularized from Tolkien's notes",
  "*": "Reconstructed — unattested form inferred from linguistic rules",
  "**": "Double-reconstructed — unattested form built on another reconstructed form",
  "#": "Extracted — base form inferred from an inflected or compound attestation",
  "†": "Archaic or poetic usage",
  "?": "Uncertain — speculative, ambiguous, or disputed reading",
  "‽": "Questionable — inconsistent or dubious manuscript form",
  "-": "Rejected or superseded — later revised by Tolkien",
  "|": "Draft form — appears only in preliminary manuscript notes",
};

const SPEECH_DESCRIPTIONS: Record<string, string> = {
  n: "Noun",
  adj: "Adjective",
  vb: "Verb",
  adv: "Adverb",
  root: "Etymological Root",
  pron: "Pronoun",
  prep: "Preposition",
  conj: "Conjunction",
  interj: "Interjection",
  pref: "Prefix",
  suf: "Suffix",
  article: "Article",
  cardinal: "Cardinal Number",
  ordinal: "Ordinal Number",
  fraction: "Fraction",
  "masc-name": "Masculine Name",
  "fem-name": "Feminine Name",
  "place-name": "Place Name",
  "proper-name": "Proper Name",
  "collective-name": "Collective Name",
  "collective-noun": "Collective Noun",
  phrase: "Phrase",
  text: "Text / Passage",
  grammar: "Grammar Note",
  phoneme: "Phoneme",
  "phonetic-rule": "Phonetic Rule",
  "phonetic-group": "Phonetic Group",
  phonetics: "Phonetics",
  "?": "Unclassified Part of Speech",
};

const LANGUAGE_NAMES: Record<string, string> = {
  np: "Neo-Primitive Elvish",
  nq: "Neo-Quenya",
  ns: "Neo-Sindarin",
  p: "Primitive Elvish",
  aq: "Ancient Quenya",
  q: "Quenya",
  van: "Vanyarin",
  at: "Ancient Telerin",
  t: "Telerin",
  os: "Old Sindarin",
  s: "Sindarin",
  norths: "North Sindarin",
  nan: "Nandorin",
  av: "Avarin",
  ed: "Edain",
  pad: "Primitive Adûnaic",
  ad: "Adûnaic",
  wes: "Westron",
  roh: "Rohanese",
  wos: "Wose",
  dun: "Dunlending",
  eas: "Easterling",
  kh: "Khuzdul",
  khx: "Khuzdul (External)",
  bs: "Black Speech",
  val: "Valarin",
  ent: "Entish",
  teng: "Tengwar",
  cir: "Cirth",
  sar: "Sarati",
  un: "Unknown Language",
  mp: "Middle Primitive Elvish",
  maq: "Middle Ancient Quenya",
  mq: "Middle Quenya",
  lin: "Lindarin",
  on: "Old Noldorin",
  n: "Noldorin",
  mt: "Middle Telerin",
  ilk: "Ilkorin / Doriathrin",
  dan: "Danian / Ossiriandic",
  lem: "Lemberin",
  tal: "Taliska",
  ep: "Early Primitive Elvish",
  eq: "Early Quenya",
  g: "Gnomish",
  en: "Early Noldorin",
  et: "Solosimpi / Early Telerin",
  eilk: "Early Ilkorin",
};

export function describeMark(mark: string): string {
  const trimmed = (mark || "").trim();
  if (!trimmed) return "";
  if (MARK_DESCRIPTIONS[trimmed]) {
    return MARK_DESCRIPTIONS[trimmed];
  }
  const parts: string[] = [];
  for (const ch of Array.from(trimmed)) {
    const desc = MARK_DESCRIPTIONS[ch];
    if (desc && !parts.includes(desc)) {
      parts.push(desc);
    }
  }
  return parts.length > 0 ? parts.join(" · ") : `Editorial mark: ${trimmed}`;
}

export function describeSpeech(speech: string): string {
  const trimmed = (speech || "").trim();
  if (!trimmed) return "";
  if (SPEECH_DESCRIPTIONS[trimmed]) {
    return SPEECH_DESCRIPTIONS[trimmed];
  }
  const tokens = trimmed.split(/\s+/);
  if (tokens.length > 1) {
    const mapped = tokens.map((tok) => SPEECH_DESCRIPTIONS[tok] || tok);
    return mapped.join(" / ");
  }
  return `Part of speech: ${trimmed}`;
}

export function describeLanguage(code: string): string {
  const trimmed = (code || "").trim();
  if (!trimmed) return "";
  const full = LANGUAGE_NAMES[trimmed];
  return full ? `${full} (${trimmed})` : `Language code: ${trimmed}`;
}

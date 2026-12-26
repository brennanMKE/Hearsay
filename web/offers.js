// Asks the server which languages it has, which of them it can speak, and who
// translates.

// The server answers within about a second. The rest is for a slow connection.
const patience = 10_000;

let by;
let voices; // by language; undefined until the voice servers have answered

/**
 * Who else gets the words, from the last answer: none, anthropic, company or
 * unknown. Undefined until there is an answer or a failure.
 */
export const translatedBy = () => by;

/** The codes of the languages on offer. Throws if there is no usable answer. */
export async function offeredLanguages() {
  try {
    const answer = await fetch("api/languages", {signal: AbortSignal.timeout(patience)});
    if (!answer.ok) throw new Error("no languages");
    const {languages, hosted, voices_known: known} = await answer.json();
    by = ["none", "anthropic", "company"].includes(hosted) ? hosted : "unknown";
    if (known) voices = Object.fromEntries(languages.map(({code, voices}) => [code, voices]));
    return languages.map(({code}) => code);
  } catch (error) {
    by ??= "unknown"; // an earlier answer still holds
    throw error;
  }
}

/** The codes of the languages on offer. Throws if there is no usable answer. */
export async function offeredLanguages() {
  const answer = await fetch("api/languages", {signal: AbortSignal.timeout(patience)});
  if (!answer.ok) throw new Error("no languages");
  const {languages, voices_known: known} = await answer.json();
  if (known) voices = Object.fromEntries(languages.map(({code, voices}) => [code, voices]));
  return languages.map(({code}) => code);
}

/**
 * False if nothing can speak the language. If that is not known yet, it is true,
 * because speaking may still work, and this asks again for the next time.
 */
export function mayHaveVoice(language) {
  if (voices) return Boolean(voices[language]?.length);
  offeredLanguages().catch(() => {});
  return true;
}

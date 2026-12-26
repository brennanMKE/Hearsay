// Asks the server which languages it has, and who translates.

// The server answers within about a second. The rest is for a slow connection.
const patience = 10_000;

let by;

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
    const {languages, hosted} = await answer.json();
    by = ["none", "anthropic", "company"].includes(hosted) ? hosted : "unknown";
    return languages.map(({code}) => code);
  } catch (error) {
    by ??= "unknown"; // an earlier answer still holds
    throw error;
  }
}

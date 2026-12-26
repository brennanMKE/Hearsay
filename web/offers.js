// Asks the server which languages it has.

// The server answers within about a second. The rest is for a slow connection.
const patience = 10_000;

/** The codes of the languages on offer. Throws if there is no usable answer. */
export async function offeredLanguages() {
  const answer = await fetch("api/languages", {signal: AbortSignal.timeout(patience)});
  if (!answer.ok) throw new Error("no languages");
  return (await answer.json()).languages.map(({code}) => code);
}

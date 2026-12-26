// Asks the server which languages it has.

// The server itself waits up to 10 seconds for the voice servers.
const patience = 15_000;

/** The codes of the languages on offer. Throws if there is no usable answer. */
export async function offeredLanguages() {
  const answer = await fetch("api/languages", {signal: AbortSignal.timeout(patience)});
  if (!answer.ok) throw new Error("no languages");
  return (await answer.json()).languages.map(({code}) => code);
}

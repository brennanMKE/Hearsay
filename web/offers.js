// Asks the server which languages it has, which of them it can speak, and who
// translates.

import {failure, refusal} from "./ask.js";

// The server answers within about a second. The rest is for a slow connection.
const patience = 10_000;

let by;
let accounts;
let voices; // by language; undefined until the voice servers have answered

/**
 * Who else gets the words, from the last answer: none, anthropic, company or
 * unknown. Undefined until there is an answer or a failure.
 */
export const translatedBy = () => by;

/** The address of the page about who may use Hearsay, for its owner only. */
export const accountsPage = () => accounts;

/** The codes of the languages on offer. An error has a code, like those of ask.js. */
export async function offeredLanguages() {
  try {
    const {languages, hosted, voices_known: known, accounts: page} = await answered();
    accounts = page === "/accounts" ? page : undefined;
    by = ["none", "anthropic", "company"].includes(hosted) ? hosted : "unknown";
    if (known) voices = Object.fromEntries(languages.map(({code, voices}) => [code, voices]));
    return languages.map(({code}) => code);
  } catch (error) {
    by ??= "unknown"; // an earlier answer still holds
    throw error;
  }
}

async function answered() {
  let response, answer;
  try {
    response = await fetch("api/languages", {signal: AbortSignal.timeout(patience)});
    const text = await response.text();
    try { answer = JSON.parse(text); } catch { /* not from Hearsay */ }
  } catch ({name}) {
    throw failure(name === "TimeoutError" ? "slow" : "network");
  }
  if (response.ok && Array.isArray(answer?.languages)) return answer;
  throw refusal(response, answer);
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

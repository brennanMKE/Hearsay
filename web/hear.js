// Asks Hearsay's server what was said in a piece of sound. Nothing is kept.

import {ask, failure} from "./ask.js";
import {encodeWAV} from "./earshot/wav.mjs";

const largest = 4 * 1024 * 1024; // bytes that the server takes

/** The longest piece of sound that the server takes, in seconds. */
export const longestPiece = (sampleRate) => (largest - 44) / 2 / sampleRate;

/** Resolves to the words, or "" if there were none. Its errors are those of ask. */
export async function hear(samples, {sampleRate, language, signal}) {
  const answer = await ask(`api/listen?language=${encodeURIComponent(language)}`,
    {type: "audio/wav", body: encodeWAV([samples], sampleRate), signal});
  if (answer.outcome === "heard") return answer.text;
  if (answer.outcome === "nothing_heard") return "";
  throw failure("down");
}

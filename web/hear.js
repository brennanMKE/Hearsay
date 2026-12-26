// Asks Hearsay's server what was said in a piece of sound. Nothing is kept.

import {encodeWAV} from "./earshot/wav.mjs";

const largest = 4 * 1024 * 1024; // bytes that the server takes
const patience = 90; // seconds for the upload and the answer

/** The longest piece of sound that the server takes, in seconds. */
export const longestPiece = (sampleRate) => (largest - 44) / 2 / sampleRate;

/**
 * Resolves to the words, or "" if there were none. An error has a code: one of
 * the server's (0014), or "network" if there was no answer.
 */
export async function hear(samples, {sampleRate, language, signal}) {
  const ending = new AbortController(); // for old Safaris without AbortSignal.any
  const end = () => ending.abort();
  let late = false;
  const timer = setTimeout(() => { late = true; end(); }, patience * 1000);
  signal.addEventListener("abort", end);
  let response, body;
  try {
    signal.throwIfAborted();
    response = await fetch(`api/listen?language=${encodeURIComponent(language)}`, {
      method: "POST", headers: {"Content-Type": "audio/wav"}, body: encodeWAV([samples], sampleRate),
      signal: ending.signal, cache: "no-store", redirect: "error",
    });
    const text = await response.text();
    try { body = JSON.parse(text); } catch { /* not from Hearsay */ }
  } catch {
    signal.throwIfAborted();
    throw failure(late ? "slow" : "network");
  } finally {
    clearTimeout(timer);
    signal.removeEventListener("abort", end);
  }
  if (response.ok && body?.outcome === "heard") return body.text;
  if (response.ok && body?.outcome === "nothing_heard") return "";
  throw failure(body?.error?.code ?? "down"); // a proxy has no code
}

const failure = (code) => Object.assign(new Error(code), {code});

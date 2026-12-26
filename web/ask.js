// Sends one request to Hearsay's server (0014). Nothing is kept.

const patience = 90; // seconds for the upload and the answer

/** An error with a code for the page to act on, and more about it. */
export const failure = (code, more) => Object.assign(new Error(code), {code, ...more});

/**
 * The error for an answer of the server. A proxy's has no code. For "limit",
 * retryAfter has the seconds to wait.
 */
export function refusal(response, answer) {
  const code = answer?.error?.code;
  const seconds = Number.parseInt(response.headers.get("Retry-After"), 10);
  return failure(typeof code === "string" ? code : "down", seconds > 0 ? {retryAfter: seconds} : {});
}

/**
 * Resolves to the JSON of the answer, or to a Blob if it is a sound. An error
 * has a code: the server's, such as busy, sign_in or limit, "slow", or "network"
 * if there was no answer. If the signal aborts, it throws the signal's reason.
 */
export async function ask(path, {type, body, signal}) {
  const ending = new AbortController(); // for old Safaris without AbortSignal.any
  const end = () => ending.abort();
  let late = false;
  const timer = setTimeout(() => { late = true; end(); }, patience * 1000);
  signal.addEventListener("abort", end);
  let response, answer;
  try {
    signal.throwIfAborted();
    response = await fetch(path, {
      method: "POST", headers: {"Content-Type": type}, body,
      signal: ending.signal, cache: "no-store", redirect: "error",
    });
    if (response.ok && response.headers.get("Content-Type")?.startsWith("audio/")) return await response.blob();
    const text = await response.text();
    try { answer = JSON.parse(text); } catch { /* not from Hearsay */ }
  } catch {
    signal.throwIfAborted();
    throw failure(late ? "slow" : "network");
  } finally {
    clearTimeout(timer);
    signal.removeEventListener("abort", end);
  }
  if (response.ok && answer?.outcome) return answer;
  throw refusal(response, answer);
}

const askJSON = (path, values, signal) => ask(path, {type: "application/json", body: JSON.stringify(values), signal});

/**
 * Resolves to {translation, pieces, missing_times, reasoned}. pieces are what to
 * speak, in order. earlier is a list of {text, translation}, oldest first.
 */
export async function translate({text, from, to, earlier, signal}) {
  const answer = await askJSON("api/translate", {text, from, to, earlier}, signal);
  if (answer.outcome === "translated" && answer.translation && Array.isArray(answer.pieces)) return answer;
  throw failure("down");
}

/** Resolves to the sound of one piece, or null if there is nothing to say in it. */
export async function speak({text, language, signal}) {
  const answer = await askJSON("api/speak", {text, language}, signal);
  if (answer instanceof Blob) return answer;
  if (answer.outcome === "nothing_to_say") return null;
  throw failure(answer.outcome === "no_voice" ? "no_voice" : "down");
}

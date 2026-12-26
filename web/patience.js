// Asks again by itself when that can help, so that nobody has to say anything
// twice. It knows the codes of ask.js, and keeps nothing.

/** Seconds after which people are told that it takes longer. */
export const lateAfter = 5;
const waits = [.5, 1, 2, 4]; // seconds between tries; the last one repeats

/**
 * How many seconds long a step is tried again, by code. A code that is not here
 * is reported at once: Hearsay's server has already asked every server it has.
 * The translation gets longer, because its model may first have to load, which
 * takes 10 to 20 seconds. A request under way is never cut short.
 */
export const patience = {
  listen: {busy: 15, network: 5},
  translate: {busy: 15, down: 25, slow: 25, network: 5},
  speak: {busy: 15, network: 5},
  languages: {busy: 15},
};
// The model may do better the second time.
const onceMore = ["wrong_language", "not_translated"];
const longestLimit = 15; // seconds that Retry-After may ask for

/**
 * Resolves to what work() does, or throws its last error.
 * @param {() => Promise} work
 * @param {object} options
 * @param {AbortSignal} options.signal ends it, also during a wait
 * @param {object} options.lasts one of patience
 * @param {() => void} options.onLate called once if it takes longer than usual
 */
export async function patiently(work, {signal, lasts, onLate = () => {}}) {
  const from = performance.now();
  const repeated = new Set();
  const timer = setTimeout(() => { if (!signal?.aborted) onLate(); }, lateAfter * 1000);
  try {
    for (let tries = 0; ; tries++) {
      try {
        return await work();
      } catch (error) {
        signal?.throwIfAborted();
        const wait = pause(error);
        if (wait === undefined) throw error;
        await sleep(wait, signal);
      }

      /** The seconds until the next try, or undefined to give up. */
      function pause({code, retryAfter = 1}) {
        if (code === "limit" || onceMore.includes(code)) {
          if (repeated.has(code)) return undefined;
          repeated.add(code);
          if (code !== "limit") return 0;
          return retryAfter <= longestLimit ? retryAfter : undefined;
        }
        const left = (lasts[code] ?? 0) - (performance.now() - from) / 1000;
        // The last try is at the very end.
        return left > 0 ? Math.min(left, waits[Math.min(tries, waits.length - 1)]) : undefined;
      }
    }
  } finally {
    clearTimeout(timer);
  }
}

function sleep(seconds, signal) {
  return new Promise((resolve, reject) => {
    const end = () => { clearTimeout(timer); reject(signal.reason); };
    const timer = setTimeout(() => { signal?.removeEventListener("abort", end); resolve(); }, seconds * 1000);
    signal?.addEventListener("abort", end, {once: true});
  });
}

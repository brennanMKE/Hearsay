// Keeps the screen on during a conversation, where the browser can. Without it,
// or if the phone refuses because its battery is low, everything else works.

export function createAwake() {
  let wanted = null; // the signal of the conversation under way
  let lock = null;
  let asking = false;

  async function ask() {
    if (!wanted || lock || asking || document.hidden) return;
    asking = true;
    try {
      const got = await navigator.wakeLock?.request("screen");
      // The browser also releases it by itself when the page is hidden.
      got?.addEventListener("release", () => { if (lock === got) lock = null; });
      if (got && !got.released) lock = got;
    } catch { /* refused */ }
    asking = false;
    if (!wanted) release();
  }
  function release() {
    wanted = null;
    lock?.release().catch(() => {});
    lock = null;
  }
  document.addEventListener("visibilitychange", ask);

  return {
    /** Keeps the screen on until the signal aborts. Call it again at any time. */
    hold(signal) {
      if (signal !== wanted) {
        wanted = signal;
        signal.addEventListener("abort", () => { if (wanted === signal) release(); }, {once: true});
      }
      ask();
    },
  };
}

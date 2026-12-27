// Loads the page again when the server has a newer one. A phone keeps an app
// from the Home Screen for days, and goes on with the page that it had.

const often = 5 * 60 * 1000; // between two questions to the server, in ms
const soon = 15 * 1000; // after one that failed: a phone that wakes up has no network yet
const calm = 5 * 1000; // since the last touch, so that nobody taps on a page that goes away

/**
 * @param {Document} page
 * @param {{isFree: () => boolean, load?: () => void}} options isFree: nothing
 *   would be lost now. load: loads the page again.
 * @returns {{used: () => void}} used: call it whenever somebody touches the page
 */
export function createUpdate(page, {isFree, load = () => location.reload()}) {
  const mine = page.querySelector("meta[name=version]").content;
  let timer = 0, asking = false, isOld = false, touched = -Infinity;

  async function ask() {
    clearTimeout(timer);
    if (page.hidden || asking) return; // coming back asks again
    if (isOld) return change();
    asking = true;
    let next = often;
    try {
      const answer = await fetch("version", {cache: "no-store", signal: AbortSignal.timeout(10_000)});
      if (!answer.ok) throw new Error("no version");
      const {version} = await answer.json();
      isOld = Boolean(mine && version) && version !== mine;
    } catch { next = soon; }
    asking = false;
    if (isOld) change();
    else timer = setTimeout(ask, next);
  }

  // Waits for a moment when nobody would mind.
  function change() {
    clearTimeout(timer);
    if (page.hidden) return;
    if (isFree() && Date.now() - touched >= calm) {
      isOld = false; // if loading fails, it is found again
      timer = setTimeout(ask, soon);
      load();
    } else timer = setTimeout(change, 1000);
  }

  page.addEventListener("visibilitychange", ask);
  timer = setTimeout(ask, often); // this page has only just been loaded
  return {used() { touched = Date.now(); }};
}

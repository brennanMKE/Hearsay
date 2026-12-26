// Draws what belongs to the latest translation: dots while it is on its way, a
// sign if it failed or may be wrong, and the button that says it again.

import {sides} from "./conversation.js";
import {say} from "./strings.js";

/**
 * @param {Document} page
 * @param {{onReplay: (side: string) => void, onRetry: (side: string) => void}} taps
 */
export function createMarks(page, {onReplay, onRetry}) {
  const halves = Object.fromEntries(sides.map((side) => [side, createHalf(side)]));

  function createHalf(side) {
    const half = page.querySelector(`.half[data-side=${side}]`);
    const note = make("div", "note"); // where the translation will be
    note.setAttribute("role", "img");
    const marks = make("div", "marks");
    const sign = make("span", "sign");
    sign.setAttribute("role", "img");
    sign.append(symbol("warning"));
    const again = make("button", "again");
    again.type = "button";
    const slow = symbol("snail"); // the next time is slower
    slow.classList.add("slow");
    again.append(symbol("voice"), slow);
    again.addEventListener("click", () => (again.dataset.does === "retry" ? onRetry : onReplay)(side));
    marks.append(sign, again);
    note.hidden = sign.hidden = again.hidden = true;
    half.querySelector(".speech").append(note);
    half.querySelector(".bar").append(marks);
    return {note, sign, again, talk: half.querySelector(".talk"), kind: ""};
  }

  function drawNote(half, language, {state, code}) {
    const kind = state === "translating" || state === "failed" ? state : "";
    if (kind !== half.kind) { // the dots would start again
      half.kind = kind;
      half.note.hidden = !kind;
      half.note.dataset.state = kind;
      half.note.replaceChildren(...(kind === "failed" ? [symbol("warning")] : kind ? [make("i"), make("i"), make("i")] : []));
    }
    if (code) half.note.dataset.code = code; // 0020 has the words for it
    else delete half.note.dataset.code;
    if (kind) half.note.setAttribute("aria-label", say(language, kind === "failed" ? "notTranslated" : "translating"));
  }

  return {
    /**
     * state is that of the half, from interpreting.js. busy: somebody is
     * talking, so nothing can be said again. covered: a message stands where
     * the words would be.
     */
    draw(side, language, state, {busy, covered}) {
      const half = halves[side];
      drawNote(half, language, covered ? {} : state);
      half.sign.hidden = !state.warns || covered;
      half.sign.setAttribute("aria-label", say(language, "mayBeWrong"));

      const {again} = half;
      const does = state.state === "failed" ? "retry" : state.voice ? "replay" : "";
      const hidden = !does || busy;
      // Otherwise a keyboard would lose its place when the button goes.
      if (hidden && page.activeElement === again) half.talk.focus();
      again.hidden = hidden;
      if (hidden) return;
      again.dataset.does = does;
      again.toggleAttribute("data-wanted", state.voice === "wanted");
      again.toggleAttribute("data-slow", does === "replay" && state.slow);
      again.toggleAttribute("data-speaking", state.state === "speaking");
      if (state.voiceCode) again.dataset.code = state.voiceCode;
      else delete again.dataset.code;
      again.setAttribute("aria-label", say(language, does === "retry" ? "retry" : state.slow ? "hearSlower" : "hearAgain"));
      again.querySelector("use").setAttribute("href", does === "retry" ? "#again" : "#voice");
    },
  };

  function make(kind, className = "") {
    return Object.assign(page.createElement(kind), {className});
  }
  function symbol(name) {
    const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("aria-hidden", "true");
    const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", `#${name}`);
    svg.append(use);
    return svg;
  }
}

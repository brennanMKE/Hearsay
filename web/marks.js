// Draws what belongs to the latest translation: dots while it is on its way, a
// sign if it may be wrong, and the button that says it again. trouble.js says
// what went wrong.

import {sides} from "./conversation.js";
import {say} from "./strings.js";

/**
 * @param {Document} page
 * @param {{onReplay: (side: string) => void}} taps
 */
export function createMarks(page, {onReplay}) {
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
    again.addEventListener("click", () => onReplay(side));
    marks.append(sign, again);
    note.hidden = sign.hidden = again.hidden = true;
    half.querySelector(".speech").append(note);
    half.querySelector(".bar").append(marks);
    return {note, sign, again, talk: half.querySelector(".talk"), kind: ""};
  }

  function drawNote(half, language, {state}) {
    const kind = state === "translating" ? state : "";
    if (kind !== half.kind) { // the dots would start again
      half.kind = kind;
      half.note.hidden = !kind;
      half.note.dataset.state = kind;
      half.note.replaceChildren(...(kind ? [make("i"), make("i"), make("i")] : []));
    }
    if (kind) half.note.setAttribute("aria-label", say(language, "translating"));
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
      const hidden = !state.voice || state.state === "failed" || state.state === "translating" || busy;
      // Otherwise a keyboard would lose its place when the button goes.
      if (hidden && page.activeElement === again) half.talk.focus();
      again.hidden = hidden;
      if (hidden) return;
      again.toggleAttribute("data-wanted", state.voice === "wanted");
      again.toggleAttribute("data-slow", Boolean(state.slow));
      again.toggleAttribute("data-speaking", state.state === "speaking");
      if (state.voiceCode) again.dataset.code = state.voiceCode;
      else delete again.dataset.code;
      again.setAttribute("aria-label", say(language, state.slow ? "hearSlower" : "hearAgain"));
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

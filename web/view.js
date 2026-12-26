// Draws the conversation and reports taps. It changes nothing by itself.

import {sides, wordsFor} from "./conversation.js";
import {fit, showEnds} from "./fit.js";
import {direction, say} from "./strings.js";

const promptSize = 2.25; // rem

/**
 * @param {Document} page
 * @param {{onTalk: (side: string) => void, onClear: () => void,
 *   onName: (side: string) => void}} taps
 * @returns {{draw: (conversation: object) => void}}
 */
export function createView(page, {onTalk, onClear, onName}) {
  const halves = Object.fromEntries(sides.map((side) => [side, createHalf(page, side, onTalk, onName)]));
  const clear = page.querySelector(".clear");
  clear.addEventListener("click", onClear);

  function drawClear(conversation) {
    for (const side of sides) {
      const language = conversation.languages[side];
      if (!language) continue;
      const word = clear.querySelector(`[data-side=${side}]`);
      word.lang = language;
      word.dir = direction(language);
      word.textContent = say(language, "clear");
    }
    const nothing = !conversation.latest;
    // Otherwise a keyboard would lose its place when the button goes.
    if (nothing && page.activeElement === clear) halves.bottom.talk.focus();
    clear.hidden = nothing;
  }

  return {
    draw(conversation) {
      const {languages} = conversation;
      const ready = sides.every((side) => languages[side]);
      for (const side of sides) halves[side].draw(languages[side], conversation.latest, ready);
      drawClear(conversation);
    },
  };
}

function createHalf(page, side, onTalk, onName) {
  const half = page.querySelector(`.half[data-side=${side}]`);
  const name = half.querySelector(".name button");
  const talk = half.querySelector(".talk");
  const box = half.querySelector(".speech");
  const words = half.querySelector(".words");
  let shown; // what is drawn, so that the same words keep their place

  const resize = () => fit(box, words, "prompt" in words.dataset ? promptSize : undefined);

  talk.addEventListener("click", () => onTalk(side));
  name.addEventListener("click", () => onName(side));
  box.addEventListener("scroll", () => showEnds(box), {passive: true});
  new ResizeObserver(resize).observe(box);

  return {
    talk,
    /** ready: both sides have a language, so that people can talk. */
    draw(language, turn, ready) {
      talk.hidden = !ready;
      if (!language) return; // choose.js covers this half
      const text = turn ? wordsFor(side, turn) : say(language, ready ? "prompt" : "wait");
      const next = JSON.stringify([language, turn?.id, text]);
      if (next === shown) return;
      shown = next;
      half.lang = language;
      half.dir = direction(language);
      name.textContent = say(language, "name");
      name.setAttribute("aria-description", say(language, "choose"));
      talk.setAttribute("aria-label", say(language, "speak"));
      words.toggleAttribute("data-prompt", !turn);
      words.textContent = text;
      box.scrollTop = 0;
      resize();
    },
  };
}

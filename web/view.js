// Draws the conversation and reports taps. It changes nothing by itself.

import {sides, wordsFor} from "./conversation.js";
import {fit, showEnds} from "./fit.js";
import {direction, say} from "./strings.js";

const promptSize = 2.25; // rem

/**
 * @param {Document} page
 * @param {{onTalk: (side: string) => void, onClear: () => void}} taps
 * @returns {{draw: (conversation: object) => void}}
 */
export function createView(page, {onTalk, onClear}) {
  const halves = Object.fromEntries(sides.map((side) => [side, createHalf(page, side, onTalk)]));
  const clear = page.querySelector(".clear");
  clear.addEventListener("click", onClear);

  function drawClear(conversation) {
    for (const side of sides) {
      const language = conversation.languages[side];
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
      for (const side of sides) halves[side].draw(conversation.languages[side], conversation.latest);
      drawClear(conversation);
    },
  };
}

function createHalf(page, side, onTalk) {
  const half = page.querySelector(`.half[data-side=${side}]`);
  const name = half.querySelector(".name");
  const talk = half.querySelector(".talk");
  const box = half.querySelector(".speech");
  const words = half.querySelector(".words");
  let shown; // what is drawn, so that the same words keep their place

  const resize = () => fit(box, words, "prompt" in words.dataset ? promptSize : undefined);

  talk.addEventListener("click", () => onTalk(side));
  box.addEventListener("scroll", () => showEnds(box), {passive: true});
  new ResizeObserver(resize).observe(box);

  return {
    talk,
    draw(language, turn) {
      const text = turn ? wordsFor(side, turn) : say(language, "prompt");
      const next = JSON.stringify([language, turn?.id, text]);
      if (next === shown) return;
      shown = next;
      half.lang = language;
      half.dir = direction(language);
      name.textContent = say(language, "name");
      talk.setAttribute("aria-label", say(language, "speak"));
      words.toggleAttribute("data-prompt", !turn);
      words.textContent = text;
      box.scrollTop = 0;
      resize();
    },
  };
}

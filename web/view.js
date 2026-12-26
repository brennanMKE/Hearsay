// Draws the conversation and reports taps. It changes nothing by itself.

import {otherSide, sides, wordsFor} from "./conversation.js";
import {fit, showEnds} from "./fit.js";
import {direction, say} from "./strings.js";

const promptSize = 2.25; // rem

/**
 * @param {Document} page
 * @param {{onTalk: (side: string) => void, onClear: () => void,
 *   onName: (side: string) => void}} taps
 * @returns {{draw: (conversation: object, prompts?: object, untranslated?: string) => void,
 *   enlarge: (side: string, larger: number) => void}} prompts has a side's
 *   message from strings.js, if it is shown instead of the latest turn.
 *   untranslated is a side that gets the original, as there is no translation. larger
 *   is how many times larger than usual a side's words are.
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
    draw(conversation, prompts = {}, untranslated) {
      const {languages} = conversation;
      const ready = sides.every((side) => languages[side]);
      for (const side of sides) halves[side].draw(languages[side], conversation.latest, ready ? prompts[side] : "other", ready,
        side === untranslated && languages[otherSide(side)]);
      drawClear(conversation);
    },
    enlarge: (side, larger) => halves[side].enlarge(larger),
  };
}

function createHalf(page, side, onTalk, onName) {
  const half = page.querySelector(`.half[data-side=${side}]`);
  const name = half.querySelector(".name button");
  const talk = half.querySelector(".talk");
  const box = half.querySelector(".speech");
  const words = half.querySelector(".words");
  let shown; // what is drawn, so that the same words keep their place
  let last = {}; // {id, text} of the turn that is drawn

  let larger = 1;

  const resize = () => fit(box, words, "prompt" in words.dataset ? promptSize : undefined, larger);

  talk.addEventListener("click", () => onTalk(side));
  name.addEventListener("click", () => onName(side));
  box.addEventListener("scroll", () => showEnds(box), {passive: true});
  new ResizeObserver(resize).observe(box);

  return {
    talk,
    enlarge(by) {
      if (by === larger) return;
      larger = by;
      const read = box.scrollTop / box.scrollHeight; // about the same words stay in sight
      resize();
      box.scrollTop = read * box.scrollHeight;
    },
    /** ready: both sides have a language, so that people can talk. original: its language, if the original is shown. */
    draw(language, latest, prompt = latest ? undefined : "prompt", ready, original) {
      talk.hidden = !ready;
      if (!language) return; // choose.js covers this half
      const turn = prompt ? undefined : latest;
      const text = turn ? (original ? turn.original : wordsFor(side, turn)) : say(language, prompt);
      const next = JSON.stringify([language, turn?.id, text, original]);
      if (next === shown) return;
      shown = next;
      // Someone is still speaking: show their newest words.
      const grew = turn && last.id === turn.id && last.text && text.startsWith(last.text);
      last = {id: turn?.id, text};
      half.lang = language;
      half.dir = direction(language);
      name.textContent = say(language, "name");
      name.setAttribute("aria-description", say(language, "choose"));
      words.toggleAttribute("data-prompt", !turn);
      words.lang = turn && original || language;
      words.dir = direction(words.lang);
      words.textContent = text;
      box.scrollTop = 0;
      resize();
      if (grew) box.scrollTop = box.scrollHeight;
    },
  };
}

// Draws the conversation and reports taps. It changes nothing by itself.

import {otherSide, sides, wordsFor} from "./conversation.js";
import {fit, showEnds} from "./fit.js";
import {crossSentences, drawSentences} from "./sentences.js";
import {writeName} from "./names.js";
import {direction, say} from "./strings.js";

const promptSize = 2.25; // rem
const fading = 12; // px at the top that mistakes.css fades below small sentences

/**
 * @param {Document} page
 * @param {{onTalk: (side: string) => void, onClear: () => void,
 *   onName: (side: string) => void}} taps
 * @returns {{draw: (conversation: object, prompts?: object, more?: {before?: object[], untranslated?: string, missed?: object}) => void,
 *   enlarge: (side: string, larger: number) => void}} prompts has a side's
 *   message from strings.js, if it is shown instead of the latest turn. before
 *   is a list of earlier turns that the listener still needs to see. untranslated
 *   is a side that gets the original of what has no translation. missed has for a
 *   side what the other person said before it spoke itself: a list of {turn,
 *   failed, speaking}. larger
 *   is how many times larger than usual a side's words are.
 */
export function createView(page, {onTalk, onClear, onName}) {
  const halves = Object.fromEntries(sides.map((side) => [side, createHalf(page, side, onTalk, onName)]));
  const clear = page.querySelector(".clear");
  clear.addEventListener("click", onClear);

  function drawClear(conversation) {
    const {main} = conversation;
    clear.lang = main;
    clear.dir = direction(main);
    clear.querySelector("span").textContent = say(main, "clear");
    const nothing = !conversation.latest;
    // Otherwise a keyboard would lose its place when the button goes.
    if (nothing && page.activeElement === clear) halves.bottom.talk.focus();
    clear.hidden = nothing;
  }

  return {
    draw(conversation, prompts = {}, {before = [], untranslated, missed = {}} = {}) {
      const {languages, latest, main} = conversation;
      const ready = sides.every((side) => languages[side]);
      for (const side of sides) {
        const isFailed = (turn) => Boolean(untranslated) && !turn.translation && !turn.crossedOut;
        // The speaker sees an earlier one only if it is the one that a message is about.
        const turns = latest ? [...before.filter((turn) => side !== latest.side || isFailed(turn)), latest] : [];
        const lines = [
          // Marked as the other person's, if this person's own words follow.
          ...(latest && missed[side] || []).map((one) => ({...one, other: side === latest.side})),
          ...turns.map((turn) => ({turn, failed: isFailed(turn)})),
        ].map((line) => {
          const {turn, failed} = line;
          return failed ? {...line, text: turn.original, language: languages[turn.side]} : {...line, text: wordsFor(side, turn), language: languages[side]};
        }).filter(({text}) => text);
        halves[side].draw(languages[side], latest, ready ? prompts[side] : "other", ready, lines, main);
      }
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

  let start = 0; // where reading begins, if nobody has scrolled

  function resize() {
    const untouched = Math.abs(box.scrollTop - start) < 2;
    fit(box, words, "prompt" in words.dataset ? promptSize : undefined, larger);
    if (untouched) toStart();
  }
  /** What is small above the latest sentence is not what people have to read first. */
  function toStart() {
    // But they know their own words, so what the other person said comes first.
    const first = words.querySelector(".sentence[data-other], .sentence:not([data-small])");
    box.scrollTop = first ? first.offsetTop - fading : 0;
    start = box.scrollTop; // no further than it goes
  }

  talk.addEventListener("click", () => onTalk(side));
  name.addEventListener("click", () => onName(side));
  box.addEventListener("scroll", () => showEnds(box), {passive: true});
  const sizes = new ResizeObserver(resize);
  sizes.observe(box);

  return {
    talk,
    enlarge(by) {
      if (by === larger) return;
      larger = by;
      const read = box.scrollTop / box.scrollHeight; // about the same words stay in sight
      const untouched = Math.abs(box.scrollTop - start) < 2;
      resize();
      if (!untouched) box.scrollTop = read * box.scrollHeight;
    },
    /**
     * ready: both sides have a language, so that people can talk. lines: the
     * sentences to show, {turn, text, language, failed, other, speaking}. failed:
     * it has no translation. other: the other person said it, above own words.
     * speaking: the voice says it now. main: the main language.
     */
    draw(language, latest, prompt = latest ? undefined : "prompt", ready, lines, main) {
      talk.hidden = !ready;
      // Dots or a sign below earlier sentences take room from them.
      const note = box.querySelector(".note");
      if (note) sizes.observe(note);
      if (!language) return; // choose.js covers this half
      // Crossed out before there was a translation: nothing is left to show.
      if (latest?.crossedOut && !lines.length) prompt ??= "prompt";
      const turn = prompt ? undefined : latest;
      const text = turn ? lines.map(({text}) => text).join("\n") : say(language, prompt);
      const next = JSON.stringify([language, main, turn?.id, text, lines.map(({language, failed, other, speaking}) => [language, failed, other, speaking])]);
      if (next === shown) {
        if (turn) crossSentences(words, lines, turn);
        return;
      }
      shown = next;
      // Someone is still speaking: show their newest words.
      const grew = turn?.side === side && last.id === turn.id && last.text && text !== last.text && text.startsWith(last.text);
      last = {id: turn?.id, text};
      half.lang = main;
      half.dir = direction(main);
      writeName(name, language, main);
      name.title = say(main, "choose");
      words.toggleAttribute("data-prompt", !turn);
      words.lang = turn && lines.at(-1)?.language || language;
      words.dir = direction(words.lang);
      if (turn) drawSentences(words, lines);
      else {
        // It asks this person to talk, so it is in their language, and below it
        // the owner of the phone can read it too.
        words.textContent = text;
        if (language !== main) {
          words.append(Object.assign(page.createElement("small"), {lang: main, dir: direction(main), textContent: say(main, prompt)}));
        }
      }
      if (turn) crossSentences(words, lines, turn);
      resize();
      toStart();
      if (grew) box.scrollTop = box.scrollHeight;
    },
  };
}

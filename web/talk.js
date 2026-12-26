// Draws the two talk buttons: a microphone, a stop square with a ring that moves
// with the voice, or a sign that something is on its way.

import {sides} from "./conversation.js";
import {label as write} from "./names.js";
import {say} from "./strings.js";

const looks = { // symbol, and label for a screen reader
  idle: ["microphone", "speak"],
  starting: ["microphone", "wait"],
  listening: ["stop", "finish"],
  finishing: ["microphone", "speak"],
  failed: ["microphone", "speak"],
};
const falling = 0.88; // of the level each time, so that the ring does not flicker

export function createTalkButtons(page) {
  const buttons = Object.fromEntries(sides.map((side) => [side, page.querySelector(`.half[data-side=${side}] .talk`)]));
  const levels = {};

  function level(side, now) {
    levels[side] = Math.max(now, (levels[side] ?? 0) * falling);
    buttons[side].style.setProperty("--level", levels[side].toFixed(2));
  }
  return {
    level,
    draw(side, language, {state, code}) {
      const [symbol, label] = looks[state];
      const button = buttons[side];
      button.dataset.state = state;
      if (code) button.dataset.code = code; // problems.js has the words for it
      else delete button.dataset.code;
      write(button, say(language, label));
      button.querySelector("use").setAttribute("href", `#${symbol}`);
      if (state !== "listening") {
        levels[side] = 0;
        level(side, 0);
      }
    },
  };
}

const prompts = {starting: "wait", listening: "speakNow", finishing: "wait"};
/** The message for a half that waits for the first words of its turn, if any. */
export const promptFor = ({state, id}) => (id === null ? prompts[state] : undefined);

// Makes the words of one half larger, in steps and back. For someone handed
// another person's phone, who can't change its settings.
//
// Only in memory, and usual again when the conversation is emptied: the next
// person may be somebody else, and the phone's owner has the phone's setting.

import {sides} from "./conversation.js";
import {say} from "./strings.js";

const steps = [1, 1.35, 1.8]; // times the usual size

/**
 * @param {Document} page
 * @param {object} conversation from createConversation
 * @param {(side: string, larger: number) => void} onChange
 */
export function createTextSize(page, conversation, onChange) {
  const halves = Object.fromEntries(sides.map((side) => [side, createHalf(side)]));
  let signal = conversation.signal;

  function createHalf(side) {
    const button = page.querySelector(`.half[data-side=${side}] .size`);
    const letters = make("span", "size-letters"), dots = make("span", "size-steps");
    letters.append(make("span"), make("span"));
    dots.append(...steps.map(() => make("i")));
    button.append(letters, dots);
    button.addEventListener("click", () => set(side, (halves[side].step + 1) % steps.length));
    return {button, letters, dots, step: 0};
  }
  function make(kind, className = "") {
    return Object.assign(page.createElement(kind), {className});
  }

  function set(side, step) {
    halves[side].step = step;
    // For the list of languages, which is as large as this half.
    for (const part of page.querySelectorAll(`:is(.half, .choice)[data-side=${side}]`)) part.style.setProperty("--larger", steps[step]);
    draw();
    onChange(side, steps[step]);
  }

  function draw() {
    for (const side of sides) {
      const language = conversation.languages[side];
      if (!language) continue;
      const {button, letters, dots, step} = halves[side];
      for (const letter of letters.children) letter.textContent = say(language, "letter");
      [...dots.children].forEach((dot, at) => dot.toggleAttribute("data-on", at <= step));
      button.setAttribute("aria-label", `${say(language, "size")} ${step + 1}/${steps.length}`);
    }
  }

  conversation.subscribe(() => {
    if (signal !== conversation.signal) { // it was emptied
      signal = conversation.signal;
      for (const side of sides) if (halves[side].step) set(side, 0);
    }
    draw();
  });
  draw();
}

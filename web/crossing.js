// The button on each half that crosses out the latest sentence, and takes that
// back. Either person can do it: the listener may be the one who notices.

import {sides} from "./conversation.js";
import {label} from "./names.js";
import {say} from "./strings.js";

/**
 * @param {Document} page
 * @param {(turn: object) => void} onCross with the latest turn, as it was before
 */
export function createCrossing(page, onCross) {
  let turn;
  const halves = sides.map((side) => {
    const half = page.querySelector(`.half[data-side=${side}]`);
    const button = page.createElement("button");
    Object.assign(button, {type: "button", className: "cross", hidden: true});
    const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("aria-hidden", "true");
    const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
    svg.append(use);
    button.append(svg);
    button.addEventListener("click", () => { if (turn) onCross(turn); });
    half.querySelector(".reader").append(button);
    const status = page.createElement("p"); // a screen reader does not say that a line goes through
    status.className = "unseen";
    status.setAttribute("aria-live", "polite");
    half.append(status);
    return {half, button, use, status};
  });

  return {
    /** The latest turn, or undefined if there is nothing to cross out now. */
    draw(latest) {
      turn = latest;
      for (const {half, button, use, status} of halves) {
        const language = half.lang; // the main one, from view.js
        const crossed = Boolean(turn?.crossedOut);
        const text = crossed ? say(language, "crossedOut") : "";
        if (status.textContent !== text) status.textContent = text;
        // Otherwise a keyboard would lose its place when the button goes.
        if (!turn && page.activeElement === button) half.querySelector(".talk").focus();
        button.hidden = !turn;
        if (!turn) continue;
        button.toggleAttribute("data-crossed", crossed);
        label(button, say(language, crossed ? "undo" : "crossOut"));
        use.setAttribute("href", crossed ? "#undo" : "#cross");
      }
    },
  };
}

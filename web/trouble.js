// Draws what problems.js decided: a symbol, a line, and a button or a link. It
// stands beside the words of a half, or in their place if there are none.

import {sides} from "./conversation.js";
import {showEnds} from "./fit.js";
import {linkOf} from "./problems.js";
import {say} from "./strings.js";

const labels = {retry: ["again", "retry"], signIn: ["person", "signIn"], account: ["info", "more"]};

/**
 * The button or link of a problem, for a reader of language.
 * @param {Document} page
 * @param {{action: string}} problem
 * @param {{language: string, hasConversation: boolean, onRetry: () => void}} options
 */
export function createAction(page, {action}, {language, hasConversation, onRetry}) {
  const [symbol, label] = labels[action];
  const link = linkOf(action, {hasConversation});
  const made = page.createElement(link ? "a" : "button");
  made.className = "pill";
  if (link) {
    made.href = link.href;
    if (link.newTab) Object.assign(made, {target: "_blank", rel: "noopener"});
  } else {
    made.type = "button";
    made.addEventListener("click", onRetry);
  }
  made.append(createSymbol(page, symbol), say(language, label));
  return made;
}

/**
 * @param {Document} page
 * @param {{onRetry: (problem: object) => void}} taps
 */
export function createTrouble(page, {onRetry}) {
  const halves = Object.fromEntries(sides.map((side) => [side, createHalf(side)]));

  function createHalf(side) {
    const half = page.querySelector(`.half[data-side=${side}]`);
    const box = page.createElement("div");
    box.className = "problem";
    box.hidden = true;
    // Apart from what is drawn, so that it is read once, whatever is drawn again.
    const spoken = page.createElement("p");
    spoken.className = "spoken";
    spoken.setAttribute("role", "status");
    // Between the words and the button that people tap next.
    half.querySelector(".speech")[side === "top" ? "before" : "after"](box);
    half.append(spoken);
    return {half, box, spoken, shown: "", read: new Set(), last: "", language: "", text: null};
  }

  const sizes = new ResizeObserver(() => { for (const {text} of Object.values(halves)) if (text) showEnds(text); });

  function announce(half, language, {message, more}, going) {
    if ((!going && message !== half.last) || language !== half.language) half.read.clear();
    half.language = language;
    half.last = message;
    if (half.read.has(message)) return;
    half.read.add(message);
    half.spoken.textContent = [message, more].filter(Boolean).map((one) => say(language, one)).join(" ");
  }

  return {
    /**
     * problem is from problemsFor, or null. alone: the half has no words to
     * show. going: something is on its way, so the same problem may come back
     * and is not news then.
     */
    draw(side, language, problem, {alone, going, hasConversation}) {
      const half = halves[side];
      const {box, spoken} = half;
      if (problem?.filler && !alone) problem = null;
      if (problem) announce(half, language, problem, going);
      else {
        if (!going) half.read.clear();
        spoken.textContent = "";
      }
      const next = problem ? JSON.stringify([language, problem, alone, hasConversation]) : "";
      if (next === half.shown) return;
      half.shown = next;
      const had = box.contains(page.activeElement);
      box.hidden = !problem;
      if (half.text) sizes.unobserve(half.text);
      half.text = null;
      if (problem) {
        half.half.dataset.problem = alone ? "alone" : "beside";
        box.dataset.message = problem.message;
        const text = half.text = page.createElement("div");
        text.className = "problem-text";
        text.append(createSymbol(page, problem.symbol), ...[problem.message, problem.more].filter(Boolean).map((message) =>
          Object.assign(page.createElement("p"), {textContent: say(language, message)})));
        text.addEventListener("scroll", () => showEnds(text), {passive: true});
        box.replaceChildren(text);
        if (problem.action) {
          box.append(createAction(page, problem, {language, hasConversation, onRetry: () => {
            half.read.clear(); // they asked, so the answer is news
            onRetry(problem);
          }}));
        }
        sizes.observe(text);
      } else {
        delete half.half.dataset.problem;
        delete box.dataset.message;
        box.replaceChildren();
      }
      // Otherwise a keyboard would lose its place when the button goes.
      if (had) (box.querySelector(".pill") ?? half.half.querySelector(".talk")).focus({preventScroll: true});
    },
  };
}

function createSymbol(page, name) {
  const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("aria-hidden", "true");
  const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
  use.setAttribute("href", `#${name}`);
  svg.append(use);
  return svg;
}

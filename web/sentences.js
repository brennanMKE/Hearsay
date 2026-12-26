// Draws sentences into the words of a half, one below the other. Numbers and
// times are bold. What people said is only ever set as text, never as HTML.

import {numbersIn} from "./numbers.js";
import {direction} from "./strings.js";

/** lines are {turn, text, language, failed, other, speaking}, as in view.js. */
export function drawSentences(words, lines) {
  const page = words.ownerDocument;
  words.replaceChildren(...lines.map(({text, language, failed, other, speaking}, at) => {
    const sentence = page.createElement("span");
    sentence.className = "sentence";
    const last = at === lines.length - 1;
    sentence.toggleAttribute("data-failed", Boolean(failed) && lines.length > 1); // which one the message is about
    sentence.toggleAttribute("data-small", !last && Boolean(failed));
    if (language !== words.lang) { // the original of one that could not be translated
      sentence.lang = language;
      sentence.dir = direction(language);
    }
    sentence.append(...numbersIn(text, language).map(({text, number}) => {
      if (!number) return text;
      const bold = page.createElement("b");
      bold.textContent = text;
      return bold;
    }));
    sentence.toggleAttribute("data-other", Boolean(other));
    sentence.toggleAttribute("data-speaking", Boolean(other && speaking));
    if (other) sentence.prepend(createVoiceSymbol(page));
    return sentence;
  }));
}

function createVoiceSymbol(page) {
  const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("aria-hidden", "true");
  const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
  use.setAttribute("href", "#voice");
  svg.append(use);
  return svg;
}

/** Crosses out those of the drawn sentences that are, or no longer. */
export function crossSentences(words, lines, latest) {
  lines.forEach(({turn: {crossedOut, id}}, at) => {
    const sentence = words.children[at];
    sentence.toggleAttribute("data-crossed", crossedOut);
    if (id === latest.id) return;
    // The mistake that the latest one corrects: read aloud, it would only confuse.
    if (crossedOut) {
      sentence.setAttribute("aria-hidden", "true");
      sentence.setAttribute("data-small", "");
    }
  });
}

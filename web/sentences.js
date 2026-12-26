// Draws sentences into the words of a half, one below the other. Numbers and
// times are bold. What people said is only ever set as text, never as HTML.

import {numbersIn} from "./numbers.js";
import {direction} from "./strings.js";

/** lines are {turn, text, language, failed}. */
export function drawSentences(words, lines) {
  const page = words.ownerDocument;
  words.replaceChildren(...lines.map(({text, language, failed}, at) => {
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
    return sentence;
  }));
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

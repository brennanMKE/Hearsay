// Draws sentences into the words of a half, one below the other. Numbers and
// times are bold. What people said is only ever set as text, never as HTML.

import {numbersIn} from "./numbers.js";

export function drawSentences(words, texts, language) {
  const page = words.ownerDocument;
  words.replaceChildren(...texts.map((text) => {
    const sentence = page.createElement("span");
    sentence.className = "sentence";
    sentence.append(...numbersIn(text, language).map(({text, number}) => {
      if (!number) return text;
      const bold = page.createElement("b");
      bold.textContent = text;
      return bold;
    }));
    return sentence;
  }));
}

/** Crosses out those of the drawn turns that are, or no longer. */
export function crossSentences(words, turns, latest) {
  turns.forEach(({crossedOut, id}, at) => {
    const sentence = words.children[at];
    sentence.toggleAttribute("data-crossed", crossedOut);
    if (id === latest.id) return;
    // The mistake that the latest one corrects: read aloud, it would only confuse.
    if (crossedOut) sentence.setAttribute("aria-hidden", "true");
  });
}

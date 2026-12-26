// Names of languages, and labels of buttons that have only a symbol.

import {direction, say} from "./strings.js";

/** A language's name for a reader of another one, or "" if they are the same. */
function nameFor(reader, language) {
  if (reader === language) return "";
  return new Intl.DisplayNames([reader], {type: "language"}).of(language);
}

/**
 * Writes a language's name as its speakers do, and small below it as the reader
 * knows it.
 */
export function writeName(element, language, reader) {
  const page = element.ownerDocument;
  const own = Object.assign(page.createElement("span"), {className: "own", lang: language, dir: direction(language), textContent: say(language, "name")});
  const other = nameFor(reader, language);
  const also = Object.assign(page.createElement("span"), {className: "also", lang: reader, dir: direction(reader), textContent: other});
  element.replaceChildren(own, ...(other ? [" ", also] : []));
}

/** For a screen reader, and for a mouse that rests on it. */
export function label(element, text) {
  if (element.title === text) return;
  element.setAttribute("aria-label", text);
  element.title = text;
}

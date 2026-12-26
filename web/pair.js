// The two languages between visits, written like "es-en": the top half, then
// the bottom half. Only these codes are stored, never anything that was said.
//
// A link such as ?languages=es-en wins over what the phone remembers, and is
// remembered in turn. It then leaves the address, so that loading the page again
// keeps a later choice. If the browser refuses to store it, it goes into the
// address instead.

import {languages} from "./strings.js";

const key = "hearsay.languages";
const parameter = "languages";

/** Reads "es-en". Undefined unless it is two different languages of the page. */
export function readPair(text) {
  const codes = (text ?? "").toLowerCase().split("-");
  const good = codes.length === 2 && codes[0] !== codes[1] && codes.every((code) => languages.includes(code));
  return good ? {top: codes[0], bottom: codes[1]} : undefined;
}

/**
 * The languages to start with: from the link, the last visit, or the phone. The
 * phone knows only its owner's, who has the bottom half. "" is not known.
 */
export function firstPair() {
  const linked = new URL(location.href).searchParams.get(parameter);
  return readPair(linked) ?? readPair(remembered()) ?? {top: "", bottom: phoneLanguage()};
}

let last; // so that closing an old tab does not undo a choice in a newer one

/** Remembers a pair, once both sides have a language. */
export function keepPair({top, bottom}) {
  const pair = top && bottom ? `${top}-${bottom}` : "";
  if (pair === last) return;
  last = pair;
  const kept = pair !== "" && remember(pair);
  const address = new URL(location.href);
  if (pair && !kept) address.searchParams.set(parameter, pair);
  else address.searchParams.delete(parameter);
  if (address.href !== location.href) history.replaceState(history.state, "", address);
}

/** The phone's own language, or "" if the page is not written in it. */
export function phoneLanguage() {
  const codes = navigator.languages.map((tag) => tag.toLowerCase().split("-")[0]);
  return codes.find((code) => languages.includes(code)) ?? "";
}

// Even reading localStorage throws where storage is blocked.
function remembered() {
  try { return localStorage.getItem(key); } catch { return null; }
}
function remember(pair) {
  try {
    if (localStorage.getItem(key) !== pair) localStorage.setItem(key, pair);
    return true;
  } catch { return false; }
}

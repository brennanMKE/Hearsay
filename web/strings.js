// Every word that the page shows or gives a screen reader, by language and
// message. Nothing else in the page may hold words. Each language has a file in
// strings/, so that somebody who speaks it can read it beside strings/en.js.
//
// So far nobody has checked any of them: see docs/languages.md. To add a
// language, copy strings/en.js, keep every message, and list it here.

import ar from "./strings/ar.js";
import cs from "./strings/cs.js";
import de from "./strings/de.js";
import en from "./strings/en.js";
import es from "./strings/es.js";
import fa from "./strings/fa.js";
import fr from "./strings/fr.js";
import hi from "./strings/hi.js";
import it from "./strings/it.js";
import ko from "./strings/ko.js";
import pt from "./strings/pt.js";
import ru from "./strings/ru.js";
import uk from "./strings/uk.js";
import zh from "./strings/zh.js";

const written = {ar, cs, de, en, es, fa, fr, hi, it, ko, pt, ru, uk, zh};

/** The codes of the languages that the page is written in. */
export const languages = Object.keys(written);

/** The messages that every language must have. */
export const messages = Object.keys(en.text);

/** Whether somebody who speaks the language has checked its text. */
export const checked = (language) => known(language).checked;

/** "ltr" or "rtl". */
export const direction = (language) => known(language).dir;

/** The words of a message, such as say("es", "clear"). */
export function say(language, message) {
  const words = known(language).text[message];
  if (!words) throw new Error(`no ${message} in ${language}`);
  return words;
}

function known(language) {
  if (!Object.hasOwn(written, language)) throw new Error("the page is not written in that language");
  return written[language];
}

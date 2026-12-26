// Lets the speaker correct by typing what was heard. A tap on their words, or on
// the pencil beside them, opens a sheet over the whole page.
//
// The sheet is never turned around, also not for the top half: a phone keyboard
// can't turn, so whoever types has to hold the phone their way anyway.

import {sides} from "./conversation.js";
import {label} from "./names.js";
import {direction, say} from "./strings.js";

const longest = 4000; // characters that the server takes in a turn
// A second tap this soon was meant for what was there before, in ms.
const doubleTap = 400;

const tidy = (text) => text.replace(/\s+/g, " ").trim();

/**
 * @param {Document} page
 * @param {object} conversation from createConversation. Emptying it closes the sheet.
 * @param {object} options
 * @param {(turn: object) => void} options.onOpen
 * @param {(turn: object, text: string) => void} options.onDone inside the tap or
 *   key press, and only if there is another text
 */
export function createCorrecting(page, conversation, {onOpen, onDone}) {
  let turn; // that can be corrected now
  let open = null; // the one in the sheet
  let openedAt = 0;

  const sheet = make("dialog", "correct");
  const field = make("textarea", "correct-words");
  Object.assign(field, {maxLength: longest, rows: 1, enterKeyHint: "done"});
  // So that nothing sends the words away to be checked or completed, as far as a
  // page can say so. The last ones are for Grammarly and LanguageTool.
  for (const [name, value] of Object.entries({
    spellcheck: "false", autocomplete: "off", autocorrect: "off", writingsuggestions: "false", translate: "no",
    "data-gramm": "false", "data-gramm_editor": "false", "data-enable-grammarly": "false", "data-lt-active": "false",
  })) field.setAttribute(name, value);
  const cancel = button("correct-cancel", "cross", close);
  const done = button("correct-done", "check", finish);
  const bar = make("div", "correct-bar");
  bar.append(cancel, done);
  sheet.append(field, bar);
  page.body.append(sheet);

  const pencils = Object.fromEntries(sides.map((side) => {
    const half = page.querySelector(`.half[data-side=${side}]`);
    const pencil = button("pencil", "pencil", show);
    pencil.hidden = true;
    half.querySelector(".marks").append(pencil);
    const words = half.querySelector(".words");
    words.addEventListener("click", (event) => {
      if (turn?.side !== side || !page.getSelection().isCollapsed) return; // somebody copies a word
      if (event.target.closest(".sentence:not(:last-child)")) return; // only the latest can be corrected
      if (event.detail < 2) show(event);
    });
    return [side, {half, pencil, words}];
  }));

  // Directly in the tap, or an iPhone does not bring up its keyboard.
  function show(event) {
    if (!turn || open) return;
    open = turn;
    const {side} = open, language = conversation.languages[side], {main} = conversation;
    sheet.dataset.side = side;
    sheet.lang = main;
    sheet.dir = direction(main);
    field.lang = language;
    field.dir = direction(language);
    sheet.setAttribute("aria-label", say(main, "correct"));
    field.setAttribute("aria-label", say(main, "correct"));
    cancel.lastChild.textContent = say(main, "cancel");
    done.lastChild.textContent = say(main, "done");
    sheet.style.setProperty("--larger", pencils[side].half.style.getPropertyValue("--larger") || 1);
    sheet.dataset.tapped = event.detail > 0 ? "yes" : "";
    field.value = open.original;
    openedAt = performance.now();
    place();
    sheet.showModal();
    field.focus();
    field.setSelectionRange(field.value.length, field.value.length);
    onOpen(open);
  }

  function finish() {
    const was = open, text = tidy(field.value);
    close();
    if (was && text && text !== tidy(was.original)) onDone(was, text);
  }

  function close() {
    if (sheet.open) sheet.close();
    forget(); // the event of closing comes later
  }

  function forget() {
    open = null;
    field.value = "";
  }

  /** Above the keyboard, which covers a part of the page on a phone. */
  function place() {
    const seen = globalThis.visualViewport;
    sheet.toggleAttribute("data-low", (seen?.height ?? innerHeight) < 200); // a phone on its side
    if (!seen || seen.scale > 1.01) { // somebody zoomed in
      sheet.style.removeProperty("--sheet-top");
      sheet.style.removeProperty("--sheet-height");
      return;
    }
    sheet.style.setProperty("--sheet-top", `${seen.offsetTop}px`);
    sheet.style.setProperty("--sheet-height", `${seen.height}px`);
  }
  for (const change of ["resize", "scroll"]) globalThis.visualViewport?.addEventListener(change, () => { if (open) place(); });

  sheet.addEventListener("close", () => {
    if (sheet.open) return; // opened again meanwhile
    // Closing gives the focus back, and after a tap a ring would only puzzle.
    if (sheet.dataset.tapped) page.activeElement?.blur();
    forget();
  });
  field.addEventListener("keydown", (event) => {
    // Enter also accepts a suggestion while somebody writes Chinese or Korean.
    if (event.key !== "Enter" || event.shiftKey || event.isComposing || event.keyCode === 229) return;
    event.preventDefault();
    finish();
  });

  function make(kind, className) {
    return Object.assign(page.createElement(kind), {className});
  }
  function button(className, symbol, tapped) {
    const made = make("button", className);
    made.type = "button";
    const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("aria-hidden", "true");
    const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", `#${symbol}`);
    svg.append(use);
    made.append(svg, make("span", ""));
    made.addEventListener("click", (event) => {
      if (open && event.detail > 0 && performance.now() - openedAt < doubleTap) return;
      tapped(event);
    });
    return made;
  }

  return {
    /** The latest turn, or undefined if nothing can be corrected now. */
    draw(latest) {
      turn = latest;
      // The conversation was emptied, perhaps because nobody used it.
      if (open && !conversation.turns.some(({id}) => id === open.id)) close();
      for (const side of sides) {
        const {half, pencil, words} = pencils[side];
        const mine = turn?.side === side;
        if (!mine && page.activeElement === pencil) half.querySelector(".talk").focus();
        pencil.hidden = !mine;
        words.toggleAttribute("data-correct", mine);
        if (mine) label(pencil, say(half.lang, "correct"));
      }
    },
  };
}

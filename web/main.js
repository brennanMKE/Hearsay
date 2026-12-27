// The main language: the one that all buttons and messages are in, on both
// halves. It is usually that of the phone's owner, who has to be able to read
// them. A globe button chooses it, and that never touches the conversation.
//
// The phone remembers only the code of a language that somebody chose.

import {sides} from "./conversation.js";
import {showEnds} from "./fit.js";
import {label, writeName} from "./names.js";
import {phoneLanguage} from "./pair.js";
import {direction, languages, say} from "./strings.js";

const key = "hearsay.main";
// A second tap this soon was meant for what was there before, in ms.
const doubleTap = 400;

/** The main language to start with. */
export const firstMain = () => remembered() || phoneLanguage() || "en";

/**
 * @param {Document} page
 * @param {object} conversation from createConversation
 * @param {{onOpen: () => void}} options onOpen: the list now covers the page
 * @returns {{open: () => void}}
 */
export function createMainLanguage(page, conversation, {onOpen}) {
  const globe = page.querySelector(".globe");
  const dialog = make("dialog", "main-language");
  const title = make("h2");
  const cross = make("button", "round");
  cross.type = "button";
  const list = make("ul", "choices");
  list.setAttribute("role", "list"); // Safari forgets it without list marks
  const bar = make("div", "choice-bar");
  cross.append(symbol("cross"));
  bar.append(symbol("globe"), title, cross);
  dialog.append(bar, list);
  page.body.append(dialog);
  let openedAt = 0;

  function draw() {
    const {main} = conversation;
    page.documentElement.lang = page.querySelector("main").lang = main;
    label(globe, `${say(main, "main")}: ${say(main, "name")}`);
    globe.querySelector("span").textContent = say(main, "name");
  }

  function open() {
    const {main} = conversation;
    dialog.lang = main;
    dialog.dir = direction(main);
    title.textContent = say(main, "main");
    dialog.setAttribute("aria-label", title.textContent);
    label(cross, say(main, "back"));
    list.replaceChildren(...[...languages].sort((a, b) => say(a, "name").localeCompare(say(b, "name"), "en")).map((code) => {
      const button = make("button");
      button.type = "button";
      writeName(button, code, main);
      if (code === main) button.setAttribute("aria-current", "true");
      button.addEventListener("click", (event) => choose(event, code));
      const item = make("li");
      item.append(button);
      return item;
    }));
    dialog.showModal();
    openedAt = performance.now();
    list.querySelector("[aria-current]").focus();
    showEnds(list);
    onOpen();
  }

  function choose(event, code) {
    if (tooSoon(event)) return;
    remember(code);
    dialog.close();
    if (event.detail > 0) page.activeElement.blur(); // after a tap a ring would only puzzle
    conversation.setMain(code);
  }
  // A keyboard's click has no detail.
  const tooSoon = (event) => event.detail > 0 && performance.now() - openedAt < doubleTap;

  globe.addEventListener("click", open);
  cross.addEventListener("click", (event) => { if (!tooSoon(event)) dialog.close(); });
  list.addEventListener("scroll", () => showEnds(list), {passive: true});
  new ResizeObserver(() => showEnds(list)).observe(list);
  conversation.subscribe(draw);
  draw();
  return {open};

  function make(kind, className = "") {
    return Object.assign(page.createElement(kind), {className});
  }
  function symbol(name) {
    const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("aria-hidden", "true");
    const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", `#${name}`);
    svg.append(use);
    return svg;
  }
}

/** The half of the phone's owner: the one with the main language, or the bottom. */
export const ownerSide = ({languages: pair, main}) => sides.find((side) => pair[side] === main) ?? "bottom";

/**
 * The language of what is written for the person of a half. If the main language
 * is on neither, the bottom one has it, or its reader would miss the notice.
 */
export function readerOf(side, {languages: pair, main}) {
  return side === "bottom" && !sides.some((one) => pair[one] === main) ? main : pair[side];
}

// Even reading localStorage throws where storage is blocked. Then it lasts
// until the page closes.
function remembered() {
  try {
    const code = localStorage.getItem(key);
    return languages.includes(code) ? code : "";
  } catch { return ""; }
}
function remember(code) {
  try { localStorage.setItem(key, code); } catch { /* see above */ }
}

// Two guides, spoken step by step and shown meanwhile, each behind the question
// mark of its half and in the language of its reader. Both say what Hearsay
// does and how to talk: a sentence or two at a time, clearly, and in turns.
//
// The one on the owner's half comes by itself once, after the notice was
// accepted for the first time. The other is for somebody who is handed the phone
// and shares no language with its owner. It also says the sentences of the
// notice.
//
// The buttons are there only while nothing has been said. Without a voice, or if
// it fails, the sentences stay to be read.

import {sides} from "./conversation.js";
import {showEnds} from "./fit.js";
import {ownerSide, readerOf} from "./main.js";
import {label} from "./names.js";
import {noticeMessages, symbols as noticeSymbols} from "./notice.js";
import {translatedBy} from "./offers.js";
import {direction, say} from "./strings.js";

const key = "hearsay.guide"; // whether this phone has said how to use Hearsay
const talking = ["howTap", "howShort", "howClear", "howFinish", "howWait", "howAnswer"];
const symbols = {
  ...noticeSymbols, howTap: "microphone", howShort: "short", howClear: "voice", howFinish: "stop", howWait: "hourglass",
  howAnswer: "turns", howCheck: "cross", howOther: "question", howAgain: "question",
};
const guides = {
  owner: {name: "guide", messages: () => ["translates", ...talking, "howCheck", "howOther", "howAgain"]},
  other: {
    name: "introduce",
    // They know what happens to their words before they are asked to talk.
    messages() {
      const notice = noticeMessages(translatedBy()), at = notice.indexOf("mistakes");
      return [...notice.slice(0, at), ...talking, ...notice.slice(at)];
    },
  },
};
let isHeard = heardBefore(); // the owner's
// A second tap this soon was meant for the first one, in ms.
const doubleTap = 400;

/**
 * @param {Document} page
 * @param {"top" | "bottom"} side the half that it is on
 * @param {object} conversation from createConversation
 * @param {object} interpreting from createInterpreting. It has the voice, so
 *   whatever stops a translation stops this too.
 * @returns {{draw: (free: boolean) => void, isOpen: boolean, first: () => void}} free: nobody is
 *   talking, and no words are on the way. Call it after every change of anything.
 *   isOpen: the sentences are in sight, after draw. first: says it, unless this
 *   phone has done so before. Call it directly from a tap.
 */
export function createIntroduction(page, side, conversation, interpreting) {
  const role = () => (side === ownerSide(conversation) ? "owner" : "other");
  const isNew = () => !isHeard && role() === "owner";
  const half = page.querySelector(`.half[data-side=${side}]`);
  const speech = half.querySelector(".speech");
  const list = make("ul", "introduction");
  list.setAttribute("role", "list"); // Safari forgets it without list marks
  const button = make("button", "guide");
  button.type = "button";
  button.append(symbol("question"));
  list.hidden = button.hidden = true;
  speech.append(list);
  half.querySelector(".bar").append(button);

  let told = null; // {to, messages, pieces, sounds}: the last one, with its sound
  let open = null; // the conversation's signal from when the sentences came
  let startedAt = 0;
  let at; // the sentence that is in sight

  function start() {
    const to = readerOf(side, conversation);
    const messages = guides[role()].messages();
    if (isNew()) remember();
    if (told?.to !== to || told.messages.join() !== messages.join()) {
      told = {to, messages, pieces: messages.map((message) => say(to, message)), sounds: []};
    }
    open = conversation.signal;
    startedAt = performance.now();
    at = told.at = undefined;
    list.lang = to;
    list.dir = direction(to);
    list.replaceChildren(...messages.map((message, i) => {
      const item = make("li"), words = make("span");
      words.textContent = told.pieces[i];
      item.append(symbol(symbols[message]), words);
      return item;
    }));
    interpreting.tell(told); // draws
    list.scrollTop = 0;
    showEnds(list);
  }

  function draw(free) {
    const {languages, latest, signal} = conversation;
    const possible = free && !latest && sides.every((side) => languages[side]);
    const speaking = Boolean(told) && interpreting.tells(told);
    if (speaking && (!possible || open !== signal)) return interpreting.stop(); // which draws again
    if (open && (!possible || open !== signal || !(speaking || told.voiceCode))) open = null;

    // Otherwise a keyboard would lose its place when the button goes.
    if (!possible && page.activeElement === button) half.querySelector(".talk").focus();
    button.hidden = !possible;
    button.toggleAttribute("data-speaking", speaking);
    button.toggleAttribute("data-new", isNew());
    list.hidden = !open;
    list.toggleAttribute("data-speaking", speaking);
    speech.toggleAttribute("data-introducing", Boolean(open));
    // The button that the sentence is about stands out.
    if (speaking && told.at !== undefined) half.dataset.step = told.messages[told.at];
    else delete half.dataset.step;
    if (!possible) return;
    label(button, say(conversation.main, open ? "finish" : guides[role()].name));
    button.querySelector("use").setAttribute("href", open ? "#cross" : "#question");
    if (speaking && told.at !== at) follow(at = told.at);
  }

  /** On a small phone the sentence that is spoken may be further down. */
  function follow(i) {
    const item = list.children[i];
    for (const one of list.children) one.toggleAttribute("data-now", one === item);
    // In the middle, or from its first line if it is too tall.
    if (item) list.scrollTop = item.offsetTop - Math.max(0, list.clientHeight - item.offsetHeight) / 2;
  }

  button.addEventListener("click", (event) => {
    if (!open) return start();
    // A keyboard's click has no detail.
    if (event.detail > 0 && performance.now() - startedAt < doubleTap) return;
    told.voiceCode = null;
    interpreting.stop();
  });
  list.addEventListener("scroll", () => showEnds(list), {passive: true});
  new ResizeObserver(() => showEnds(list)).observe(list);

  return {draw, get isOpen() { return Boolean(open); }, first() { if (isNew()) start(); }};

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

// Even using localStorage throws where storage is blocked. Then the guide comes
// again on the next visit.
function heardBefore() {
  try { return localStorage.getItem(key) === "heard"; } catch { return false; }
}
function remember() {
  isHeard = true;
  try { localStorage.setItem(key, "heard"); } catch { /* see above */ }
}

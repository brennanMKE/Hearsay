// The introduction, for somebody who is handed the phone and doesn't know why:
// a wave button that says the sentences of the notice in their language, and
// shows them meanwhile. Only on the top half. The bottom one is the owner's.
//
// It is there only while nothing has been said, and never speaks by itself.
// Without a voice, or if it fails, the sentences stay to be read.

import {sides} from "./conversation.js";
import {showEnds} from "./fit.js";
import {label} from "./names.js";
import {noticeMessages, symbols} from "./notice.js";
import {translatedBy} from "./offers.js";
import {direction, say} from "./strings.js";

const side = "top";
// A second tap this soon was meant for the first one, in ms.
const doubleTap = 400;

/**
 * @param {Document} page
 * @param {object} conversation from createConversation
 * @param {object} interpreting from createInterpreting. It has the voice, so
 *   whatever stops a translation stops this too.
 * @returns {{draw: (free: boolean) => void, isOpen: boolean}} free: nobody is
 *   talking, and no words are on the way. Call it after every change of anything.
 *   isOpen: the sentences are in sight, after draw.
 */
export function createIntroduction(page, conversation, interpreting) {
  const half = page.querySelector(`.half[data-side=${side}]`);
  const speech = half.querySelector(".speech");
  const list = make("ul", "introduction");
  list.setAttribute("role", "list"); // Safari forgets it without list marks
  const button = make("button", "wave");
  button.type = "button";
  button.append(symbol("wave"));
  list.hidden = button.hidden = true;
  speech.append(list);
  half.querySelector(".bar").append(button);

  let told = null; // {to, messages, pieces, sounds}: the last one, with its sound
  let open = null; // the conversation's signal from when the sentences came
  let startedAt = 0;
  let at; // the sentence that is in sight

  function start() {
    const to = conversation.languages[side];
    const messages = noticeMessages(translatedBy());
    if (told?.to !== to || told.messages.join() !== messages.join()) {
      told = {to, messages, pieces: messages.map((message) => say(to, message)), sounds: []};
    }
    open = conversation.signal;
    startedAt = performance.now();
    at = undefined;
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
    list.hidden = !open;
    speech.toggleAttribute("data-introducing", Boolean(open));
    if (!possible) return;
    label(button, say(conversation.main, open ? "finish" : "introduce"));
    button.querySelector("use").setAttribute("href", open ? "#cross" : "#wave");
    if (speaking && told.at !== at) follow(at = told.at);
  }

  /** On a small phone the sentence that is spoken may be further down. */
  function follow(i) {
    const item = list.children[i];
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

  return {draw, get isOpen() { return Boolean(open); }};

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

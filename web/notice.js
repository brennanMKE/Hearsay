// The notice: what the phone does, what happens to the words, that there are
// mistakes, and that the voice is a computer. Both people read it at once, each
// in their own half.
//
// It comes by itself before the first conversation on a phone, and any time
// from the information symbol, for somebody who is handed the phone. The phone
// remembers only one fixed word: which wording was accepted.

import {sides} from "./conversation.js";
import {showEnds} from "./fit.js";
import {direction, say} from "./strings.js";

const key = "hearsay.notice";
// "local": the words stay on the owner's servers. "hosted": they are sent to a
// company, or may be. That covers "local" too.
const accepts = (by) => (by === "none" ? "local" : "hosted");

const patience = 4000; // ms until it says "may be sent" instead of waiting
// A second tap this soon was meant for what was there before, in ms.
const doubleTap = 400;

const sent = {none: [], anthropic: ["sentToAnthropic"], company: ["sentToCompany"], unknown: ["maybeSent"]};
// In a long language the sentences may be this much smaller, if all of them are
// then in sight.
const smaller = [1, .96, .92, .88, .85];

/** The symbol of index.html beside each sentence. */
export const symbols = {
  translates: "translates", notSaved: "not-saved", sentToAnthropic: "company", sentToCompany: "company", maybeSent: "company",
  mistakes: "mistakes", computerVoice: "computer-voice",
};

/**
 * The sentences of the notice, in order, as messages of strings.js. by is what
 * translatedBy() of offers.js says; before that is known, "unknown" is right.
 */
export const noticeMessages = (by = "unknown") => ["translates", "notSaved", ...sent[by], "mistakes", "computerVoice"];

/**
 * @param {Document} page
 * @param {object} conversation from createConversation
 * @param {object} options
 * @param {() => string | undefined} options.translatedBy see offers.js
 * @param {() => string | undefined} options.accountsPage see offers.js
 * @param {() => void} options.onAccept runs directly inside the tap or key press
 *   on the button, every time, so it may start sound on an iPhone
 * @param {(why: {asked: boolean}) => void} options.onOpen the notice now covers
 *   the page. asked: somebody opened it, and it did not come by itself
 */
export function createNotice(page, conversation, {translatedBy, accountsPage = () => undefined, onAccept = () => {}, onOpen = () => {}}) {
  const dialog = page.querySelector(".notice");
  const accept = dialog.querySelector(".accept");
  const about = page.querySelector(".about");
  const people = dialog.querySelector(".people");
  const lists = Object.fromEntries(sides.map((side) => [side, dialog.querySelector(`section[data-side=${side}] ul`)]));
  let accepted = remembered();
  let by; // what the open notice says; undefined while it waits for the server
  let asked = false;
  let openedAt = 0;
  let waiting = 0;

  const due = () => !accepted || (accepted === "local" && accepts(translatedBy() ?? "none") !== "local");

  /** Call it after every change of the languages or of what is known. */
  function draw() {
    const {languages} = conversation;
    const ready = sides.every((side) => languages[side]);
    about.hidden = !ready;
    if (!ready) return;
    label(about, "about");
    if (dialog.open) {
      // Once it has said something, it does not change while people read.
      if (by === undefined && translatedBy()) write(translatedBy());
    } else if (due()) open(false);
  }

  function open(byHand) {
    asked = byHand;
    label(accept, "understood");
    write(translatedBy());
    linkToPeople();
    dialog.showModal();
    dialog.focus({preventScroll: true}); // so that a screen reader starts at the top
    openedAt = performance.now();
    clearTimeout(waiting);
    if (by === undefined) waiting = setTimeout(() => { if (by === undefined) write("unknown"); }, patience);
    for (const list of Object.values(lists)) {
      fit(list);
      list.scrollTop = 0;
    }
    onOpen({asked});
  }

  /** Not when it comes by itself: people first have to accept it. */
  function linkToPeople() {
    const address = accountsPage();
    people.hidden = !asked || !address;
    if (people.hidden) return;
    people.href = address;
    people.target = conversation.latest ? "_blank" : ""; // leaving would end the conversation
    people.textContent = say(conversation.languages.bottom, "people");
  }

  function write(now) {
    by = now;
    const {languages} = conversation;
    // Without an answer it says only what is true in any case, and can't be accepted.
    const messages = noticeMessages(by ?? "none");
    for (const side of sides) {
      const half = lists[side].parentElement;
      half.lang = languages[side];
      half.dir = direction(languages[side]);
      half.querySelector("h2").textContent = say(languages[side], "about");
      lists[side].replaceChildren(...messages.map((message) => sentence(languages[side], message)));
      for (const item of lists[side].children) sizes.observe(item);
      fit(lists[side]);
    }
    accept.hidden = by === undefined;
    dialog.setAttribute("aria-busy", String(by === undefined));
  }

  function sentence(language, message) {
    const item = page.createElement("li");
    const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("aria-hidden", "true");
    const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", `#${symbols[message]}`);
    svg.append(use);
    const words = page.createElement("span");
    words.dataset.message = message;
    words.textContent = say(language, message);
    item.append(svg, words);
    return item;
  }

  /** Writes a message into a button, for both people. */
  function label(button, message) {
    for (const side of sides) {
      const language = conversation.languages[side];
      const word = button.querySelector(`[data-side=${side}]`);
      word.lang = language;
      word.dir = direction(language);
      word.textContent = say(language, message);
    }
  }

  /** All in sight if possible. If not, as for very large text, they scroll at the usual size. */
  function fit(list) {
    const fits = (size) => {
      list.style.setProperty("--fit", size);
      return list.scrollHeight <= list.clientHeight;
    };
    if (!smaller.some(fits)) list.style.setProperty("--fit", 1);
    showEnds(list);
  }

  // In the next frame, because it changes the sizes that are watched.
  let fitting = 0;
  const sizes = new ResizeObserver(() => {
    cancelAnimationFrame(fitting);
    fitting = requestAnimationFrame(() => { for (const list of Object.values(lists)) fit(list); });
  });
  for (const list of Object.values(lists)) {
    sizes.observe(list);
    list.addEventListener("scroll", () => showEnds(list), {passive: true});
  }

  about.addEventListener("click", () => open(true));
  accept.addEventListener("click", (event) => {
    // A keyboard's click has no detail.
    if (event.detail > 0 && performance.now() - openedAt < doubleTap) return;
    onAccept();
    if (accepted !== "hosted") remember(accepted = accepts(by));
    dialog.close();
    // Closing gives the focus back, and after a tap a ring would only puzzle.
    if (event.detail > 0) page.activeElement.blur();
    // The button that was used before may be gone, such as a language in a list.
    else if (page.activeElement === page.body) page.querySelector(".half[data-side=bottom] .talk").focus({preventScroll: true});
  });
  // Escape closes it only if somebody opened it. A browser may close it anyway
  // the second time; then it comes back.
  dialog.addEventListener("cancel", (event) => { if (!asked) event.preventDefault(); });
  dialog.addEventListener("close", draw);

  return {draw};
}

// Even reading localStorage throws where storage is blocked. Then it is
// accepted until the page is closed.
function remembered() {
  try {
    const word = localStorage.getItem(key);
    return ["local", "hosted"].includes(word) ? word : undefined;
  } catch { return undefined; }
}
function remember(word) {
  try { localStorage.setItem(key, word); } catch { /* it asks again next time */ }
}

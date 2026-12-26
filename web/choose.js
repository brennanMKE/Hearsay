// Lets each person choose a language, in their own half.
//
// A half without a language is covered by a list of names until somebody taps
// one. Tapping a name later opens the same list over that half, and then the
// rest of the page waits. Choosing the other side's language swaps the two, so
// both sides never have the same one.

import {otherSide, sides} from "./conversation.js";
import {showEnds} from "./fit.js";
import {label, writeName} from "./names.js";
import {offeredLanguages} from "./offers.js";
import {patience, patiently} from "./patience.js";
import {listProblem, waitsForAccount} from "./problems.js";
import {createAction} from "./trouble.js";
import {direction, languages as written, say} from "./strings.js";

// A second tap this soon was meant for what was there before, in ms.
const doubleTap = 400;

/**
 * @param {Document} page
 * @param {object} conversation from createConversation
 * @param {() => void} openMain opens the list of main.js. A first list covers the
 *   button for it.
 */
export function createChooser(page, conversation, openMain) {
  const main = page.querySelector("main");
  const nameOf = (side) => main.querySelector(`.half[data-side=${side}] .name button`);
  const panels = Object.fromEntries(sides.map((side) => [side, createPanel(side)]));
  let codes; // on offer; undefined while they load
  let failed = ""; // the code of why there is no list
  let changing = ""; // the side that opened its list to change its language
  let picked = ""; // the language that waits for a yes, because words would go
  let changedAt = -Infinity;

  function createPanel(side) {
    const panel = make("div", {className: "choice", hidden: true, tabIndex: -1});
    panel.dataset.side = side;
    panel.setAttribute("role", "dialog");
    main.append(panel);
    return {panel, shown: ""};
  }

  async function load() {
    codes = undefined;
    failed = "";
    draw();
    try {
      const offered = await patiently(offeredLanguages, {lasts: patience.languages});
      const both = written.filter((code) => offered.includes(code));
      if (both.length < 2) throw new Error("too few languages");
      codes = both.sort((a, b) => say(a, "name").localeCompare(say(b, "name"), "en"));
      dropOthers();
    } catch ({code}) {
      failed = code ?? "internal";
    }
    draw();
  }

  // A remembered language may not be on offer any more.
  function dropOthers() {
    if (conversation.latest) return;
    const {top, bottom} = conversation.languages;
    const still = (code) => (codes.includes(code) ? code : "");
    conversation.setLanguages({top: still(top), bottom: still(bottom)});
  }

  function pick(side, code) {
    const now = conversation.languages;
    if (code !== now[side] && conversation.latest && picked !== code) {
      picked = code;
      draw();
      return;
    }
    changing = picked = "";
    const other = otherSide(side);
    if (code !== now[side]) conversation.setLanguages({[side]: code, [other]: code === now[other] ? now[side] : now[other]});
    draw();
  }

  function change(side) {
    changing = side;
    picked = "";
    if (failed) load();
    else draw();
  }
  function close() {
    changing = picked = "";
    draw();
  }

  function draw() {
    const {languages, main: reader} = conversation;
    const open = sides.filter((side) => changing === side || !languages[side]);
    let focus;
    for (const side of sides) {
      const {panel, shown} = panels[side];
      const isOpen = open.includes(side);
      const next = isOpen ? JSON.stringify([reader, languages[side], languages[otherSide(side)] !== "", changing === side, picked, codes, failed]) : "";
      if (next === shown) continue;
      panels[side].shown = next;
      changedAt = performance.now();
      const had = panel.contains(page.activeElement);
      panel.hidden = !isOpen;
      panel.replaceChildren(...(isOpen ? contents(side) : []));
      if (isOpen) {
        const list = panel.querySelector(".choices");
        if (list) showEnds(list);
      }
      if (isOpen && (had || changing === side)) focus = panel.querySelector("[data-first]") ?? panel;
      else if (had) focus = nameOf(side);
    }
    // One list may also cover the middle, but two would overlap there.
    main.toggleAttribute("data-two-lists", open.length > 1);
    for (const side of sides) {
      panels[side].panel.inert = changing !== "" && changing !== side;
      main.querySelector(`.half[data-side=${side}]`).inert = changing !== "" || open.includes(side);
    }
    // Between two lists the middle is in sight, and has the main language.
    main.querySelector(".seam").inert = open.length === 1 || changing !== "";
    focus?.focus({preventScroll: true});
    // The chosen name may be further down a long list.
    if (focus?.matches(".choices *")) focus.scrollIntoView({block: "nearest"});
  }

  function contents(side) {
    const {panel} = panels[side];
    const reader = conversation.main;
    panel.lang = reader;
    panel.dir = direction(reader);
    panel.setAttribute("aria-label", say(reader, "choose"));
    panel.setAttribute("aria-busy", String(!codes && !failed));

    const bar = make("div", {className: "choice-bar"});
    if (changing === side) bar.append(symbol("globe"));
    else {
      const globe = button("round", () => openMain());
      label(globe, `${say(reader, "main")}: ${say(reader, "name")}`);
      globe.append(symbol("globe"));
      bar.append(globe);
    }
    if (changing === side && !picked) {
      const cross = button("round", () => close());
      label(cross, say(reader, "back"));
      cross.append(symbol("cross"));
      bar.append(cross);
    }
    if (picked) return [bar, question(side, reader)];
    if (failed) return [bar, problem(reader)];
    return codes ? [bar, list(side)] : [bar];
  }

  function list(side) {
    const {languages} = conversation;
    const all = make("ul", {className: "choices"});
    all.setAttribute("role", "list"); // Safari forgets it without list marks
    all.toggleAttribute("data-few", codes.length <= 4);
    for (const code of codes) {
      const name = button("", () => pick(side, code));
      writeName(name, code, conversation.main);
      if (code === languages[side]) name.setAttribute("aria-current", "true");
      const item = make("li");
      item.append(name);
      all.append(item);
    }
    (all.querySelector("[aria-current]") ?? all.querySelector("button")).dataset.first = "";
    all.addEventListener("scroll", () => showEnds(all), {passive: true});
    return all;
  }

  function question(side, reader) {
    const box = make("div", {className: "choice-question"});
    const name = make("p", {className: "choice-name"});
    writeName(name, picked, reader);
    const loses = make("p", {id: "choice-loses", textContent: say(reader, "loses")});
    const back = button("pill", () => { picked = ""; draw(); });
    back.dataset.first = "";
    back.setAttribute("aria-describedby", loses.id);
    back.append(symbol("cross"), say(reader, "back"));
    const yes = button("pill", () => pick(side, picked));
    yes.append(symbol("bin"), say(reader, "clear"));
    const answers = make("div", {className: "choice-answers"});
    answers.append(back, yes);
    box.append(name, loses, answers);
    return box;
  }

  function problem(reader) {
    const box = make("div", {className: "choice-question"});
    const {message, symbol: sign, action} = listProblem(failed);
    const what = make("p", {textContent: say(reader, message)});
    what.setAttribute("role", "alert");
    const does = createAction(page, {action}, {language: reader, hasConversation: Boolean(conversation.latest), onRetry: load});
    does.dataset.first = "";
    box.append(symbol(sign), what, does);
    return box;
  }

  function button(className, tapped) {
    const made = make("button", {type: "button", className});
    made.addEventListener("click", tapped);
    return made;
  }
  function make(kind, values = {}) {
    return Object.assign(page.createElement(kind), values);
  }
  function symbol(name) {
    const svg = page.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("aria-hidden", "true");
    const use = page.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", `#${name}`);
    svg.append(use);
    return svg;
  }

  // Before any button gets it. A keyboard's click has no detail.
  main.addEventListener("click", (event) => {
    const second = event.detail > 0 && performance.now() - changedAt < doubleTap;
    const outside = changing && !panels[changing].panel.contains(event.target);
    if (!second && !outside) return;
    event.stopPropagation();
    event.preventDefault();
    if (outside && !second) close();
  }, true);
  page.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !changing) return;
    event.preventDefault();
    close();
  });
  for (const {panel} of Object.values(panels)) {
    new ResizeObserver(() => {
      const list = panel.querySelector(".choices");
      if (list) showEnds(list);
    }).observe(panel);
  }

  return {
    draw, change,
    /** Asks for the languages. */
    start: load,
    /** Somebody came back to the page, and may have signed in elsewhere. */
    back() { if (waitsForAccount(failed)) load(); },
  };
}

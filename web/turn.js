// Turns the top half around, for someone sitting opposite. Everything in it
// turns with it, by data-turned on <main>, which style.css reads. The phone
// remembers it as one fixed word, or nothing.

import {say} from "./strings.js";

const key = "hearsay.turned";

/**
 * @param {Document} page
 * @param {object} conversation from createConversation
 */
export function createTurning(page, conversation) {
  const main = page.querySelector("main");
  const button = page.querySelector(".turn");
  let turned = remembered();

  function draw() {
    main.toggleAttribute("data-turned", turned);
    button.setAttribute("aria-pressed", String(turned));
    const {top, bottom} = conversation.languages;
    const language = bottom || top; // the bottom half is the phone's owner's
    if (!language) return;
    button.lang = language;
    button.setAttribute("aria-label", say(language, "turn"));
  }

  button.addEventListener("click", () => {
    turned = !turned;
    remember(turned);
    draw();
  });
  conversation.subscribe(draw);
  draw();
}

// Even reading localStorage throws where storage is blocked. Then it lasts
// until the page closes.
function remembered() {
  try { return localStorage.getItem(key) === "yes"; } catch { return false; }
}
function remember(turned) {
  try {
    if (turned) localStorage.setItem(key, "yes");
    else localStorage.removeItem(key);
  } catch { /* see above */ }
}

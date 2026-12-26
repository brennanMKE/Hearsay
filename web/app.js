// Puts the parts together. Nothing that was said leaves memory: not into
// storage, the address, the title or the console.

import {createChooser} from "./choose.js";
import {createConversation} from "./conversation.js";
import {createIdle} from "./idle.js";
import {firstPair, keepPair} from "./pair.js";
import {createView} from "./view.js";

const idleTime = 10 * 60 * 1000;

// Exported for the page tests, which import this same module. A side without a
// language yet has "", and then nobody can talk.
export const conversation = createConversation(firstPair());

const view = createView(document, {
  onTalk: talk,
  onClear: () => conversation.empty(),
  onName: (side) => chooser.change(side),
});
const chooser = createChooser(document, conversation);

const idle = createIdle(idleTime, () => conversation.empty());

// Called when a side's talk button is pressed. Listening starts here (0017).
function talk(side) {}

conversation.subscribe(() => view.draw(conversation));
conversation.subscribe(idle.used);
conversation.subscribe(chooser.draw);
conversation.subscribe(() => keepPair(conversation.languages));
view.draw(conversation);
chooser.start();
keepPair(conversation.languages);

for (const use of ["pointerdown", "keydown", "scroll"]) {
  document.addEventListener(use, idle.used, {capture: true, passive: true});
}
// Timers may have stood still in the meantime.
document.addEventListener("visibilitychange", idle.check);
addEventListener("pageshow", idle.check);
// A browser can keep a closed page to show it again.
addEventListener("pagehide", () => conversation.empty());

// Puts the parts together. Nothing that was said leaves memory: not into
// storage, the address, the title or the console.

import {createAwake} from "./awake.js";
import {createChooser} from "./choose.js";
import {createConversation, sides} from "./conversation.js";
import {createIdle} from "./idle.js";
import {createListening} from "./listening.js";
import {createNotice} from "./notice.js";
import {translatedBy} from "./offers.js";
import {firstPair, keepPair} from "./pair.js";
import {createTalkButtons, promptFor} from "./talk.js";
import {createView} from "./view.js";

const idleTime = 10 * 60 * 1000;

// Whether the microphone stays open between turns. Not decided until the test on
// a real iPhone (0013). Open, an iPhone may play the voice quietly or from the
// earpiece. Closed, each turn waits until it is open again, and words said
// before the stop square appears are lost.
const keepMicrophoneOpen = false;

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

const awake = createAwake();
const buttons = createTalkButtons(document);
export const listening = createListening({
  conversation,
  keepOpen: keepMicrophoneOpen,
  onChange: draw,
  onLevel: buttons.level,
  onFinished: finished,
});

// Called when a side's talk button is pressed.
function talk(side) {
  awake.hold(conversation.signal);
  listening.press(side);
}

const notice = createNotice(document, conversation, {
  translatedBy,
  // Inside the tap that accepts the notice: 0018 can unlock sound here. A phone
  // that accepted it on an earlier visit does not come by, so talk() has to
  // unlock it too.
  onAccept: () => {},
  // The notice covers the stop buttons, so nothing may go on listening. If it
  // comes by itself, people have to agree again before any words are sent.
  onOpen: ({asked}) => {
    if (!asked) return conversation.empty();
    for (const side of sides) if (["starting", "listening"].includes(listening.of(side).state)) listening.press(side);
  },
});

// A turn is over: {id, side, text, ended}. Translating starts here (0018).
function finished(turn) {}

function draw() {
  const states = Object.fromEntries(sides.map((side) => [side, listening.of(side)]));
  for (const side of sides) if (conversation.languages[side]) buttons.draw(side, conversation.languages[side], states[side]);
  view.draw(conversation, Object.fromEntries(sides.map((side) => [side, promptFor(states[side])])));
}

conversation.subscribe(draw);
conversation.subscribe(idle.used);
conversation.subscribe(chooser.draw);
conversation.subscribe(() => keepPair(conversation.languages));
conversation.subscribe(notice.draw);
draw();
chooser.start().then(notice.draw);
notice.draw();
keepPair(conversation.languages);

for (const use of ["pointerdown", "keydown", "scroll"]) {
  document.addEventListener(use, idle.used, {capture: true, passive: true});
}
// Timers may have stood still in the meantime.
document.addEventListener("visibilitychange", idle.check);
document.addEventListener("visibilitychange", () => { if (document.hidden) listening.leave(); });
addEventListener("pageshow", idle.check);
// A browser can keep a closed page to show it again.
addEventListener("pagehide", () => conversation.empty());

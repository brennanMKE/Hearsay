// Puts the parts together. Nothing that was said leaves memory: not into
// storage, the address, the title or the console.

import {createAwake} from "./awake.js";
import {createChooser} from "./choose.js";
import {createConversation, otherSide, sides, wordsFor} from "./conversation.js";
import {createCorrecting} from "./correct.js";
import {createCrossing} from "./crossing.js";
import {createIdle} from "./idle.js";
import {createIntroduction} from "./introduce.js";
import {createInterpreting} from "./interpreting.js";
import {createListening} from "./listening.js";
import {createMainLanguage, firstMain, ownerSide} from "./main.js";
import {createMarks} from "./marks.js";
import {createNotice} from "./notice.js";
import {createInvite} from "./invite.js";
import {accountsPage, translatedBy} from "./offers.js";
import {firstPair, keepPair} from "./pair.js";
import {problemsFor, waitsForAccount} from "./problems.js";
import {createTalkButtons, promptFor} from "./talk.js";
import {createTextSize} from "./textsize.js";
import {createTrouble} from "./trouble.js";
import {createTurning} from "./turn.js";
import {createUpdate} from "./update.js";
import {createView} from "./view.js";
import {createVoice} from "./voice.js";

const idleTime = 10 * 60 * 1000;

// Whether the microphone stays open between turns. Not decided until the test on
// a real iPhone (0013). Open, an iPhone may play the voice quietly or from the
// earpiece. Closed, each turn waits until it is open again, and words said
// before the stop square appears are lost.
const keepMicrophoneOpen = false;

// Exported for the page tests, which import this same module. A side without a
// language yet has "", and then nobody can talk.
export const conversation = createConversation(firstPair(), firstMain());

const view = createView(document, {
  onTalk: talk,
  onClear: () => conversation.empty(),
  onName: (side) => chooser.change(side),
});
const chooser = createChooser(document, conversation, () => mainLanguage.open());
createTextSize(document, conversation, view.enlarge);
createTurning(document, conversation);

const idle = createIdle(idleTime, () => conversation.empty());

const awake = createAwake();
const buttons = createTalkButtons(document);
export const listening = createListening({
  conversation,
  keepOpen: keepMicrophoneOpen,
  onChange: draw,
  onLevel: buttons.level,
  onFinished: (turn) => interpreting.start(turn),
});
export const voice = createVoice();
export const interpreting = createInterpreting({conversation, listening, voice, onChange: draw});
const guides = Object.fromEntries(sides.map((side) => [side, createIntroduction(document, side, conversation, interpreting)]));
const marks = createMarks(document, {onReplay: (side) => interpreting.replay(side)});
const trouble = createTrouble(document, {onRetry({what, side}) {
  if (what === "translation") return interpreting.retry(side);
  voice.unlock(); // in the tap, for the translation that follows
  listening.retry(side);
}});

const crossing = createCrossing(document, (turn) => {
  conversation.crossOut(turn.id, !turn.crossedOut);
  if (turn.crossedOut) voice.unlock(); // its translation may go on, and is then spoken
});

const correcting = createCorrecting(document, conversation, {
  onOpen: () => interpreting.stop(), // nobody needs to hear a mistake to its end
  onDone({id, side}, text) {
    conversation.crossOut(id);
    voice.unlock();
    interpreting.start({id: conversation.add(side, text, {replaces: id}), side, text});
  },
});

// Called when a side's talk button is pressed.
function talk(side) {
  awake.hold(conversation.signal);
  interpreting.stop(); // first, so that the voice is off when a microphone closes
  listening.press(side);
  voice.unlock(); // an iPhone allows it only in a tap, and a turn can end without one
}

const notice = createNotice(document, conversation, {
  translatedBy,
  accountsPage,
  // In the tap that accepts the notice. A phone that accepted it on an earlier
  // visit does not come by, so talk() unlocks sound too.
  onAccept({asked}) {
    voice.unlock();
    if (!asked) guides[ownerSide(conversation)].first();
  },
  // The notice covers the stop buttons, so nothing may go on listening. If it
  // comes by itself, people have to agree again before any words are sent.
  onOpen: ({asked}) => {
    if (asked) quiet();
    else conversation.empty();
  },
});
const mainLanguage = createMainLanguage(document, conversation, {onOpen: quiet});
const invite = createInvite(document, conversation, accountsPage);

// Something covers the stop buttons.
function quiet() {
  interpreting.stop();
  for (const side of sides) if (["starting", "listening"].includes(listening.of(side).state)) listening.press(side);
}

function draw() {
  const {main} = conversation;
  const states = Object.fromEntries(sides.map((side) => [side, listening.of(side)]));
  for (const side of sides) if (conversation.languages[side]) buttons.draw(side, main, states[side]);
  const busy = sides.some((side) => ["starting", "listening"].includes(states[side].state));
  // First, as it may stop the voice, and a message gives way to it.
  for (const side of sides) guides[side].draw(!busy && sides.every((side) => states[side].state !== "finishing"));
  const translations = Object.fromEntries(sides.map((side) => [side, interpreting.of(side)]));
  const prompts = Object.fromEntries(sides.map((side) => [side, promptFor(states[side])]));
  const {latest, turns} = conversation;
  // What the listener has not heard yet, and the mistake that was corrected.
  const ids = [...interpreting.unheard, latest?.replaces];
  const before = turns.filter(({id}) => ids.includes(id));
  const missed = Object.fromEntries(sides.map((side) => [side, interpreting.missed(side)]));
  const missedTurns = Object.fromEntries(sides.map((side) => [side,
    missed[side].list.map((one) => ({...one, turn: turns.find(({id}) => id === one.id)}))]));
  view.draw(conversation, prompts, {before, missed: missedTurns, untranslated: sides.find((side) => translations[side].state === "failed")});
  const problems = problemsFor(states, translations);
  for (const side of sides) {
    // Told only to who missed it: the other half shows something newer. But
    // both have to know that somebody must sign in.
    const found = problemsFor(states, {[side]: missed[side], [otherSide(side)]: {state: "idle"}});
    for (const one of waitsForAccount(missed[side].code) ? sides : [side]) problems[one] ??= found[one];
  }
  const going = sides.some((side) => states[side].state === "finishing" || [translations, missed].some((all) => all[side].state === "translating"));
  for (const side of sides) {
    if (!conversation.languages[side]) continue;
    const hasWords = latest && !prompts[side] && (wordsFor(side, latest) || translations[side].state !== "idle" || (side !== latest.side && [...before, ...missedTurns[side].map(({turn}) => turn)].some(({translation}) => translation)));
    const introducing = guides[side].isOpen;
    trouble.draw(side, main, introducing ? null : problems[side], {alone: !hasWords, going: going || introducing, hasConversation: Boolean(latest) || states[side].canRetry});
    marks.draw(side, main, translations[side], {busy, covered: Boolean(prompts[side])});
  }
  // Only once all its words are here, or they would come back by themselves.
  const settled = sides.every((side) => ["idle", "failed"].includes(states[side].state));
  for (const part of [crossing, correcting]) part.draw(settled ? latest : undefined);
}

conversation.subscribe(draw);
conversation.subscribe(idle.used);
conversation.subscribe(chooser.draw);
conversation.subscribe(() => keepPair(conversation.languages));
conversation.subscribe(notice.draw);
draw();
conversation.subscribe(invite.draw);
chooser.start().then(() => { notice.draw(); invite.draw(); });
notice.draw();
keepPair(conversation.languages);

// A new version waits while there is anything that loading the page would end.
const update = createUpdate(document, {isFree: () => !conversation.latest
  && sides.every((side) => listening.of(side).state === "idle" && !guides[side].isOpen)
  && !document.querySelector("dialog[open], .choice:not([hidden])")});

for (const use of ["pointerdown", "keydown", "input", "scroll"]) {
  for (const used of [idle.used, update.used]) document.addEventListener(use, used, {capture: true, passive: true});
}
// Timers may have stood still in the meantime.
document.addEventListener("visibilitychange", idle.check);
document.addEventListener("visibilitychange", () => {
  if (!document.hidden) return;
  interpreting.stop();
  listening.leave();
});
addEventListener("pageshow", idle.check);
// Somebody may have signed in, in another tab. A browser says only one of these
// if the tabs are in different windows. A second try changes nothing.
document.addEventListener("visibilitychange", signedIn);
addEventListener("focus", signedIn);
function signedIn() {
  if (document.hidden) return;
  chooser.back();
  for (const side of sides) {
    const heard = listening.of(side), {state, code, voiceCode} = interpreting.of(side);
    if (heard.state === "failed" && waitsForAccount(heard.code)) listening.retry(side);
    if ([code, interpreting.missed(side).code].some(waitsForAccount)) interpreting.retry(side);
    else if (waitsForAccount(voiceCode)) interpreting.replay(side);
  }
}
// A browser can keep a closed page to show it again.
addEventListener("pagehide", () => conversation.empty());

// Listens to one turn at a time: the microphone, when a turn is over, and its
// words. It draws nothing. Sound is only in memory, and is dropped once its
// words are known or the conversation is emptied.

import {startCapture} from "./earshot/capture.mjs";
import {TurnController} from "./earshot/controller.mjs";
import {hear, longestPiece} from "./hear.js";
import {patience, patiently} from "./patience.js";

// All in seconds.
export const quietEnds = 3; // quiet that ends a turn, to be tried with people
const nothingEnds = 10; // quiet that ends it if nobody has spoken yet
const longestTurn = 120; // so that a noisy room does not keep it going
const pause = 0.6; // quiet after which the words so far appear
const warmUp = 1; // a new microphone can give digital silence at first

/**
 * A half is in one of these states:
 *   idle       nothing is going on
 *   starting   pressed, but what is said now is lost: the microphone is not
 *              ready, or paused
 *   listening  it hears
 *   finishing  the microphone is done with this turn, and words are on the way
 *   failed     see code
 *
 * code is null or why something failed: microphone_refused, microphone_missing,
 * microphone_busy, microphone_unsupported, microphone_failed, microphone_lost,
 * nothing_heard, network, or one from the server, such as busy or down. While
 * listening it means that words so far could not be fetched. They are tried
 * again when the turn ends.
 *
 * @param {object} options
 * @param options.conversation gets the words. Emptying it stops everything.
 * @param {boolean} options.keepOpen whether the microphone stays open between
 *   turns. What it hears then is thrown away.
 * @param {() => void} options.onChange a state may have changed
 * @param {(side: string, level: number) => void} options.onLevel how loud the
 *   voice is, from 0 to 1, about 50 times a second
 * @param {(turn: {id: number, side: string, text: string, ended: string}) => void} options.onFinished
 *   a turn is over and all its words are in the conversation. Once for each
 *   turn that has words. ended is tap, quiet, limit, lost or hidden.
 */
export function createListening({conversation, keepOpen = false, onChange = () => {}, onLevel = () => {}, onFinished = () => {},
  capture = startCapture}) {
  let turns = []; // those that are not over, oldest first
  let microphone = null; // {ending, sampleRate, seconds, awake}; sampleRate is 0 until it is open
  let paused = false;
  let watched = null;
  let lastSettled = Promise.resolve();

  const active = () => turns.find(({state}) => state === "starting" || state === "listening");

  function press(side) {
    watch(conversation.signal);
    const turn = active();
    if (turn) {
      if (turn.controller?.open || (turn.side === side && turn.state === "listening")) return finish(turn, "tap");
      drop(turn);
      if (turn.side === side) { // changed their mind before it could hear
        if (!keepOpen) closeMicrophone();
        return onChange();
      }
      // Nothing was said yet, so the other person takes over.
    }
    begin(side);
  }

  function begin(side) {
    // A new try replaces a failed one, and old notes are out of date.
    for (const old of turns.filter((old) => old.state === "failed" && (old.side === side || !old.controller))) drop(old);
    const before = lastSettled;
    let settle;
    lastSettled = new Promise((resolve) => { settle = resolve; });
    turns.push({side, language: conversation.languages[side], state: "starting", code: null, id: null, ended: null,
      controller: null, heard: 0, quietFrom: 0, speaking: false, late: false, before, settle});
    if (!microphone) openMicrophone(); // at once, while the tap still counts
    onChange();
  }

  async function openMicrophone() {
    const mine = microphone = {ending: new AbortController(), sampleRate: 0, seconds: 0, awake: false};
    try {
      const {sampleRate} = await capture({
        signal: mine.ending.signal,
        onBlock: (block) => { if (microphone === mine) take(block); },
        onLost: () => { if (microphone === mine) lose(); },
      });
      if (microphone !== mine) return mine.ending.abort();
      mine.sampleRate = sampleRate;
    } catch (error) {
      if (microphone !== mine) return;
      microphone = null;
      const turn = active();
      if (turn) fail(turn, microphoneCodes[error?.name] ?? "microphone_failed");
      return;
    }
    if (document.hidden) leave(); // they went away while it asked
  }

  function closeMicrophone() {
    microphone?.ending.abort();
    microphone = null;
  }

  function lose() {
    microphone = null;
    const turn = active();
    if (!turn) return;
    if (turn.controller) finish(turn, "lost");
    else fail(turn, "microphone_lost");
  }

  function take(block) {
    const {sampleRate} = microphone;
    if (!sampleRate) return;
    const seconds = block.length / sampleRate;
    microphone.seconds += seconds;
    microphone.awake ||= microphone.seconds >= warmUp || block.some((sample) => sample !== 0);
    const turn = active();
    if (!turn || paused || !microphone.awake) return;
    turn.controller ??= control(turn, sampleRate);
    if (turn.state === "starting") {
      turn.state = "listening";
      onChange();
    }
    turn.heard += seconds;
    turn.controller.push(block);
    onLevel(turn.side, loudness(block));

    const quiet = turn.speaking ? 0 : turn.heard - turn.quietFrom;
    if (turn.heard >= longestTurn) finish(turn, "limit");
    // A sound that has just begun may be the next word.
    else if (quiet >= (turn.controller.open ? quietEnds : nothingEnds) && !turn.controller.segmenter.sounding) finish(turn, "quiet");
  }

  function control(turn, sampleRate) {
    return new TurnController({
      sampleRate,
      automatic: false, // only finish() ends a turn
      queue: {attempts: 1}, // patiently() tries again
      segmenter: {pause, longest: Math.min(30, longestPiece(sampleRate))},
      transcribe: async ({samples}, {signal}) => {
        await turn.before; // so that the turns stay in order
        try {
          return await patiently(() => hear(samples, {sampleRate, language: turn.language, signal}),
            {signal, lasts: patience.listen, onLate: () => { turn.late = true; onChange(); }});
        } finally { turn.late = false; }
      },
      onSpeechStart: () => { turn.speaking = true; },
      onSpeechEnd: (reason) => {
        if (reason !== "pause") return; // it was reported before
        turn.speaking = false;
        turn.quietFrom = turn.heard - pause;
      },
      onPartial: (text) => {
        show(turn, text);
        onChange();
      },
      onTurn: (text) => {
        show(turn, text);
        if (turn.ended === "lost") fail(turn, "microphone_lost"); // they may still be speaking
        else forget(turn);
        onChange();
        onFinished({id: turn.id, side: turn.side, text, ended: turn.ended});
      },
      onEmpty: () => { if (turn.ended) nothing(turn); },
      onError: ({code = "internal"}) => {
        turn.code = code;
        if (turn.ended) {
          turn.state = "failed";
          turn.settle();
        }
        onChange();
      },
    });
  }

  function show(turn, text) {
    if (turn.id === null) turn.id = conversation.add(turn.side, text);
    else conversation.update(turn.id, {original: text});
  }

  function finish(turn, ended) {
    turn.ended = ended;
    turn.state = "finishing";
    if (!keepOpen) closeMicrophone();
    const again = turn.code !== null;
    turn.code = null;
    turn.controller.finish(); // may already end it
    if (again) turn.controller?.retry();
    else if (turn.state === "finishing" && turns.includes(turn) && !turn.controller.open) nothing(turn);
    onChange();
  }

  const nothing = (turn) => fail(turn, turn.ended === "lost" ? "microphone_lost" : "nothing_heard");

  /** Ends a turn with a note, and nothing to try again. */
  function fail(turn, code) {
    Object.assign(turn, {state: "failed", code, controller: null});
    turn.settle();
    onChange();
  }

  function forget(turn) {
    turns = turns.filter((other) => other !== turn);
    turn.settle();
  }

  function drop(turn) {
    turn.controller?.cancel();
    forget(turn);
  }

  function watch(signal) {
    if (signal === watched) return;
    watched = signal;
    signal.addEventListener("abort", () => {
      closeMicrophone();
      paused = false;
      for (const turn of turns) drop(turn);
      onChange();
    }, {once: true});
  }

  /** Call it when the page is hidden: nobody expects it to listen then. */
  function leave() {
    if (microphone && !microphone.sampleRate) return; // perhaps hidden by the question for permission
    const turn = active();
    if (turn?.controller?.open) finish(turn, "hidden");
    else if (turn) drop(turn);
    closeMicrophone();
    onChange();
  }

  return {
    /**
     * A talk button was pressed. It starts a turn, or ends the one under way,
     * also if it is the other person's. If nothing was said in that one yet,
     * it goes to the other person instead. Call it directly from a click.
     */
    press,
    leave,

    /**
     * Ignores all sound until resume(), because it is Hearsay's own voice. A
     * turn under way goes on afterwards. A press meanwhile waits in "starting".
     */
    pause() {
      if (paused) return;
      paused = true;
      const turn = active();
      if (!turn) return;
      turn.controller?.segmenter.flush(); // keeps the words so far
      turn.state = "starting";
      onChange();
    },
    resume() { paused = false; },

    /** {state, code, id, canRetry, late} of a half. id is of the turn, once it has words. late: they take longer than usual. */
    of(side) {
      const mine = turns.filter((turn) => turn.side === side);
      const now = mine.find((turn) => turn === active()) ?? mine.find(({state}) => state === "failed") ?? mine[0];
      const code = now?.code ?? mine.find((turn) => turn.code)?.code ?? null;
      return {state: now?.state ?? "idle", code, id: now?.id ?? null, canRetry: mine.some(canRetry), late: now?.late ?? false};
    },
    /** Tries sound again that could not be sent. Nobody has to repeat it. */
    retry(side) {
      for (const turn of turns.filter((turn) => turn.side === side && canRetry(turn))) {
        turn.code = null;
        if (turn.state === "failed") turn.state = "finishing";
        turn.controller.retry();
      }
      onChange();
    },

    get keepOpen() { return keepOpen; },
    /** Counts from the end of the next turn. */
    set keepOpen(on) { keepOpen = on; },
  };
}

const canRetry = (turn) => Boolean(turn.code && turn.controller);

const microphoneCodes = {
  NotAllowedError: "microphone_refused",
  NotFoundError: "microphone_missing",
  NotReadableError: "microphone_busy",
  NotSupportedError: "microphone_unsupported",
};

// From a quiet room, 0, to a loud voice, 1.
function loudness(block) {
  let sum = 0;
  for (const sample of block) sum += sample * sample;
  const decibels = 10 * Math.log10(sum / block.length + 1e-10);
  return Math.min(1, Math.max(0, (decibels + 50) / 42));
}

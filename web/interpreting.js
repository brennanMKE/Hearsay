// Translates each finished turn and speaks it to the other person. It draws
// nothing. Sound is only in memory, and is dropped with the conversation.

import {speak, translate} from "./ask.js";
import {otherSide, sides} from "./conversation.js";
import {mayHaveVoice} from "./offers.js";

/** Seconds after the voice in which the microphone is still ignored. */
export const afterVoice = 0.4;
const context = 4; // earlier turns that go along; the server takes 6
const waitMost = 3; // earlier sentences that still wait to be heard
const reading = 5; // seconds in which a sentence without a voice is read

/**
 * Somebody may speak again before their last sentence was heard. Then the two
 * belong together: the listener sees both, and hears what is missing in order.
 * unheard has the ids of those earlier turns.
 *
 * of(side) is what a half shows about the latest turn, with those before it.
 * One that is crossed out counts as nothing:
 *   id       of the turn, or null
 *   state    idle, translating, speaking (from asking for the voice until it is
 *            over), or failed: there is no translation
 *   code     why it failed: the server's code, or network
 *   voice    null if there is nothing to hear again, ready, or wanted: it should
 *            have been heard, but was not, or not to its end
 *   voiceCode  why it was not heard: no_voice, refused (the browser wants a tap),
 *            interrupted, unplayable, network, or one from the server. null if
 *            somebody tapped or hid the page
 *   missingTimes, reasoned  the server's warnings
 *   warns    whether to show a warning, also if there is no translation of an
 *            earlier turn that was not heard. Also true on the half of the speaker,
 *            who gets nothing else of all this
 *
 * @param {object} options
 * @param options.conversation gets the translations. Emptying it stops everything.
 * @param options.listening it ignores sound while the voice plays
 * @param options.voice from createVoice
 * @param {() => void} options.onChange a state may have changed
 */
export function createInterpreting({conversation, listening, voice, onChange = () => {}}) {
  const jobs = new Map(); // by the turn's id
  let together = {id: null, earlier: []}; // the latest turn, and those before it that were not heard
  let run = null; // {list, ending}: the jobs that are being spoken
  let muted = false;
  let unmuting = 0;
  let watched = null;

  const talking = () => sides.some((side) => ["starting", "listening"].includes(listening.of(side).state));
  const latest = () => jobs.get(conversation.latest?.id);
  /** The latest turn and those before it that were not heard, without what is crossed out. */
  const current = () => [...together.earlier, together.id].map((id) => jobs.get(id)).filter((job) => job && !job.crossedOut);
  const unsaid = (job) => job.said < job.pieces.length;

  function waits(job, listener) {
    if (!job || job.crossedOut || job.side !== listener) return false;
    if (job.voiceCode === "no_voice") return performance.now() - job.shownAt < reading * 1000;
    return job.state === "translating" || unsaid(job);
  }

  function start({id, side, text}) {
    watch();
    drop(id);
    // Only what is on the screen can be heard again.
    for (const old of jobs.values()) if (!current().includes(old)) old.sounds = [];
    const {languages, turns} = conversation;
    const turn = turns.find((turn) => turn.id === id);
    if (!turn) return;
    const job = {id, side: otherSide(side), text, from: languages[side], to: languages[otherSide(side)], ending: new AbortController(),
      state: "translating", code: null, missingTimes: [], reasoned: false, pieces: [], sounds: [], said: 0, shownAt: 0,
      heard: false, voiceCode: null, crossedOut: turn.crossedOut};
    jobs.set(id, job);
    // Someone corrected it. The old translation is wrong now.
    if (turn.original !== text || turn.translation) conversation.update(id, {original: text, translation: ""});
    if (!job.crossedOut) work(job); // or when that is taken back
  }

  async function work(job) {
    const {signal} = job.ending;
    const {id, text, from, to} = job;
    Object.assign(job, {state: "translating", code: null});
    onChange();
    let answer;
    try {
      answer = await translate({text, from, to, earlier: before(id), signal});
    } catch (error) {
      if (signal.aborted) return;
      Object.assign(job, {state: "failed", code: error.code ?? "internal"});
      onChange();
      return sayUnheard(); // an earlier one may have waited for this
    }
    if (signal.aborted) return;
    const {translation, pieces, missing_times: missingTimes, reasoned} = answer;
    Object.assign(job, {state: "idle", pieces, missingTimes: missingTimes ?? [], reasoned: Boolean(reasoned), shownAt: performance.now()});
    conversation.update(id, {translation});
    sayUnheard();
  }

  /** Speaks what the listener has not heard, once all of it is translated. */
  function sayUnheard() {
    const list = current();
    if (run || !latest() || latest().silent || talking() || document.hidden) return;
    if (list.some(({state}) => state === "translating") || !list.some(unsaid)) return;
    say(list.filter(unsaid));
  }

  /** What was said before a turn. One that failed partway has no translation. */
  function before(id) {
    const {turns} = conversation;
    return turns.slice(0, turns.findIndex((turn) => turn.id === id))
      .filter(({original, translation, crossedOut}) => original && translation && !crossedOut)
      .slice(-context).map(({original, translation}) => ({text: original, translation}));
  }

  /** all: also what was heard before. */
  async function say(list, {rate = 1, all = false} = {}) {
    hush();
    for (const job of list) job.voiceCode = null;
    if (!mayHaveVoice(list[0].to)) {
      for (const job of list) job.voiceCode = "no_voice";
      return onChange();
    }
    const mine = run = {list, ending: new AbortController()};
    const {signal} = mine.ending;
    onChange();
    const pieces = list.flatMap((job) => job.pieces.map((_, i) => ({job, i})).slice(all ? 0 : job.said));
    const coming = fetchSounds(pieces, signal);
    let at = 0;
    try {
      for (; at < pieces.length; at++) {
        const {job, i} = pieces[at];
        // No waiting for a sound that is here: an iPhone may want it in the tap.
        const sound = job.sounds[i] === undefined ? await coming[at] : job.sounds[i];
        if (signal.aborted) return;
        if (sound) {
          mute();
          job.heard = true;
          await voice.play(sound, rate);
          if (signal.aborted) return;
        }
        job.said = Math.max(job.said, i + 1);
      }
    } catch (error) {
      if (signal.aborted) return;
      for (const {job} of pieces.slice(at)) job.voiceCode = error.code ?? "internal";
    }
    hush();
    onChange();
    if (at === pieces.length) sayUnheard(); // what arrived meanwhile
  }

  /** Asks for the sounds one after another, ahead of the voice. */
  function fetchSounds(pieces, signal) {
    let last = Promise.resolve();
    return pieces.map(({job, i}) => {
      last = last.then(async () => {
        const {sounds} = job;
        if (sounds[i] !== undefined) return sounds[i];
        const sound = await speak({text: job.pieces[i], language: job.to, signal});
        signal.throwIfAborted();
        return sounds[i] = sound;
      });
      last.catch(() => {}); // say() may never get to it
      return last;
    });
  }

  function mute() {
    clearTimeout(unmuting);
    muted = true;
    listening.pause();
  }

  /** Ends the voice and its requests. */
  function hush() {
    if (!run) return;
    run.ending.abort();
    run = null;
    voice.stop();
    if (!muted) return;
    muted = false;
    unmuting = setTimeout(() => listening.resume(), afterVoice * 1000);
  }

  function drop(id) {
    const job = jobs.get(id);
    if (!job) return;
    job.ending.abort();
    if (run?.list.includes(job)) hush();
    jobs.delete(id);
  }

  function stop() {
    watch();
    hush();
    voice.stop(); // the silence too
    for (const job of jobs.values()) job.silent = true;
    onChange();
  }

  function watch() {
    const {signal} = conversation;
    if (signal === watched) return;
    watched = signal;
    signal.addEventListener("abort", () => {
      for (const id of [...jobs.keys()]) drop(id);
      voice.clear();
      onChange();
    }, {once: true});
  }

  /** Ends the work on a turn. Its translation stays, in case it is taken back. */
  function crossOut(job) {
    job.crossedOut = true;
    job.ending.abort();
    if (run?.list.includes(job)) {
      for (const one of run.list) one.heard = false; // so that it is offered again
      hush();
    }
    job.sounds = [];
  }
  function takeBack(job) {
    Object.assign(job, {crossedOut: false, ending: new AbortController()});
    if (job.state === "translating") work(job);
  }

  conversation.subscribe(() => {
    const {turns, latest: now} = conversation;
    if ((now?.id ?? null) !== together.id) {
      const before = now ? [...together.earlier, together.id] : [];
      const crossedOut = (id) => turns.find((turn) => turn.id === id)?.crossedOut;
      together = {id: now?.id ?? null,
        earlier: before.filter((id) => !crossedOut(id) && waits(jobs.get(id), otherSide(now.side))).slice(-waitMost)};
    }
    for (const turn of turns) {
      const job = jobs.get(turn.id);
      if (job && job.crossedOut !== turn.crossedOut) (turn.crossedOut ? crossOut : takeBack)(job);
    }
  });

  return {
    /**
     * Translates a turn that is in the conversation, {id, side, text}, and speaks
     * it. Again with another text, it replaces the original and the translation.
     */
    start,

    /**
     * Ends the voice at once. What is on its way is shown but not spoken. Call it
     * before anything that opens or closes the microphone: an iPhone that is
     * still playing when the microphone closes stays quiet.
     */
    stop,

    /** The ids of earlier turns that the listener has not heard, oldest first. */
    get unheard() { return [...together.earlier]; },

    /** Says the latest turn again to a side. rate below 1 is slower. Call it directly from a tap. */
    replay(side, {rate = 1} = {}) {
      if (this.of(side).voice === null || talking()) return;
      const list = current().filter(({pieces}) => pieces.length);
      hush();
      if (!list[0].sounds[0]) voice.unlock(); // the tap would be over before it is here
      say(list, {rate, all: true});
    },

    /** Tries a failed translation again. */
    retry(side) {
      const job = latest();
      if (job?.side !== side || job.crossedOut || job.state !== "failed") return;
      job.silent = false;
      voice.unlock();
      work(job);
    },

    of(side) {
      const job = latest(), list = current();
      const warns = list.some((one) => one.missingTimes.length || one.reasoned || (one !== job && one.state === "failed"));
      if (job?.side !== side) return {id: null, state: "idle", code: null, voice: null, voiceCode: null, missingTimes: [], reasoned: false, warns};
      const spoken = list.filter(({pieces}) => pieces.length);
      const state = run ? "speaking" : list.some(({state}) => state === "translating") ? "translating" : job.crossedOut ? "idle" : job.state;
      const voiceCode = spoken.find(({voiceCode}) => voiceCode)?.voiceCode ?? null;
      const silent = state === "translating" || state === "failed" || voiceCode === "no_voice"
        || spoken.every(({pieces, sounds}) => pieces.every((_, i) => sounds[i] === null));
      const heard = run || (spoken.every(({heard}) => heard) && !voiceCode);
      return {id: job.id, state, code: job.crossedOut ? null : job.code, voiceCode, warns,
        missingTimes: list.flatMap(({missingTimes}) => missingTimes), reasoned: list.some(({reasoned}) => reasoned),
        voice: silent ? null : heard ? "ready" : "wanted"};
    },
  };
}

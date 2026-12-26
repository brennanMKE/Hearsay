// Translates each finished turn and speaks it to the other person. It draws
// nothing. Sound is only in memory, and is dropped with the conversation.

import {speak, translate} from "./ask.js";
import {otherSide, sides} from "./conversation.js";
import {mayHaveVoice} from "./offers.js";
import {patience, patiently} from "./patience.js";

/** Seconds after the voice in which the microphone is still ignored. */
export const afterVoice = 0.4;
/** How fast the slower replay is. Nobody has listened to it yet (0027). */
export const slowRate = 0.8;
const context = 4; // earlier turns that go along; the server takes 6
const waitMost = 3; // earlier sentences that still wait to be heard
const reading = 5; // seconds in which a sentence without a voice is read
const staysFor = 2; // turns that a missed sentence is there for: the answer, and one more

/**
 * Somebody may speak again before their last sentence was heard. Then the two
 * belong together: the listener sees both, and hears what is missing in order.
 * unheard has the ids of those earlier turns.
 *
 * If the listener speaks instead, they missed it. Then it is theirs to see until
 * it was heard, and it is spoken before the answer: everything in the order of
 * time. missed(side) has those. All else is about the latest turn.
 *
 * of(side) is what a half shows about the latest turn, with those before it.
 * One that is crossed out counts as nothing:
 *   id       of the turn, or null
 *   state    idle, translating, speaking (from asking for the voice until it is
 *            over), or failed: at least one of them has no translation, and
 *            others may still be heard
 *   code     why it failed: the server's code, or network
 *   late     the translation takes longer than usual
 *   voice    null if there is nothing to hear again, ready, or wanted: it should
 *            have been heard, but was not, or not to its end
 *   voiceCode  why it was not heard: no_voice, refused (the browser wants a tap),
 *            interrupted, unplayable, network, or one from the server. null if
 *            somebody tapped or hid the page
 *   slow     whether the next replay is the slower one
 *   missingTimes, reasoned  the server's warnings
 *   warns    whether to show a warning. Also true on the half of the speaker,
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
  let missed = []; // {id, turns}: what was not heard before its listener spoke, and the turns since
  let run = null; // {list, ending}: the jobs that are being spoken
  let muted = false;
  let unmuting = 0;
  let watched = null;

  const talking = () => sides.some((side) => ["starting", "listening"].includes(listening.of(side).state));
  const latest = () => jobs.get(conversation.latest?.id);
  /** The latest turn and those before it that were not heard, without what is crossed out. */
  const current = () => [...together.earlier, together.id].map((id) => jobs.get(id)).filter((job) => job && !job.crossedOut);
  const unsaid = (job) => job.said < job.pieces.length;

  /** Those that were missed, oldest first, until they are heard to the end. */
  const missing = () => missed.map(({id}) => jobs.get(id)).filter((job) => job && !job.crossedOut && (job.state !== "idle" || unsaid(job) || !job.heard));
  const isMissed = (job) => missed.some(({id}) => id === job.id);
  /** The missed one that comes next. One that failed gives way. */
  const nextMissed = () => missing().find((job) => job.state === "translating" || (job.state === "idle" && unsaid(job) && !job.voiceCode));

  function waits(job, listener) {
    if (!job || job.crossedOut || job.side !== listener) return false;
    if (job.voiceCode === "no_voice") return performance.now() - job.shownAt < reading * 1000;
    if (job.state === "failed") return job.code !== "too_large"; // can be tried again
    return job.state === "translating" || unsaid(job);
  }

  function start({id, side, text}) {
    watch();
    drop(id);
    // Only what is on the screen can be heard again.
    for (const old of jobs.values()) if (!current().includes(old) && !isMissed(old)) old.sounds = [];
    const {languages, turns} = conversation;
    const turn = turns.find((turn) => turn.id === id);
    if (!turn) return;
    const job = {id, side: otherSide(side), text, from: languages[side], to: languages[otherSide(side)], ending: new AbortController(),
      state: "translating", code: null, late: false, missingTimes: [], reasoned: false, pieces: [], sounds: [], said: 0, shownAt: 0,
      heard: false, voiceCode: null, slow: false, crossedOut: turn.crossedOut};
    jobs.set(id, job);
    // Someone corrected it. The old translation is wrong now.
    if (turn.original !== text || turn.translation) conversation.update(id, {original: text, translation: ""});
    if (!job.crossedOut) work(job); // or when that is taken back
    sayUnheard(); // what was missed need not wait for this translation
  }

  async function work(job) {
    const {signal} = job.ending;
    const {id, text, from, to} = job;
    Object.assign(job, {state: "translating", code: null, late: false});
    onChange();
    let answer;
    try {
      answer = await patiently(() => translate({text, from, to, earlier: before(id), signal}),
        {signal, lasts: patience.translate, onLate: () => { job.late = true; onChange(); }});
    } catch (error) {
      if (signal.aborted) return;
      Object.assign(job, {state: "failed", code: error.code ?? "internal", late: false});
      onChange();
      return sayUnheard(); // an earlier one may have waited for this
    }
    if (signal.aborted) return;
    const {translation, pieces, missing_times: missingTimes, reasoned} = answer;
    Object.assign(job, {state: "idle", late: false, pieces, missingTimes: [...(missingTimes ?? []), ...(answer.missing_amounts ?? [])], reasoned: Boolean(reasoned), shownAt: performance.now()});
    conversation.update(id, {translation});
    sayUnheard();
  }

  /** Speaks what was missed, and then what the listener has not heard, once all of it is translated. */
  function sayUnheard() {
    if (run || !latest() || latest().silent || talking() || document.hidden) return;
    const next = nextMissed();
    if (next) {
      if (next.state !== "translating") say([next]);
      return;
    }
    const list = current();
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
      onChange();
      if (isMissed(list[0])) sayUnheard();
      return;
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
          job.at = i;
          onChange();
          if (signal.aborted) return;
          await voice.play(sound, rate);
          if (signal.aborted) return;
        }
        job.said = Math.max(job.said ?? 0, i + 1);
      }
    } catch (error) {
      if (signal.aborted) return;
      for (const {job} of pieces.slice(at)) job.voiceCode = error.code ?? "internal";
      for (const job of list) job.slow = rate < 1; // the same again
    }
    hush();
    onChange();
    // What arrived meanwhile. A missed one that has no voice now gives way.
    if (at === pieces.length || isMissed(list[0])) sayUnheard();
  }

  /** Asks for the sounds one after another, ahead of the voice. */
  function fetchSounds(pieces, signal) {
    let last = Promise.resolve();
    return pieces.map(({job, i}) => {
      last = last.then(async () => {
        const {sounds} = job;
        if (sounds[i] !== undefined) return sounds[i];
        const sound = await patiently(() => speak({text: job.pieces[i], language: job.to, signal}), {signal, lasts: patience.speak});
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
    for (const job of jobs.values()) Object.assign(job, {silent: true, slow: false});
    onChange();
  }

  function watch() {
    const {signal} = conversation;
    if (signal === watched) return;
    watched = signal;
    signal.addEventListener("abort", () => {
      for (const id of [...jobs.keys()]) drop(id);
      hush(); // what tell() says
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

  /** The voice of a missed one may work now. */
  function allowVoices() {
    for (const job of missing()) if (job.voiceCode !== "no_voice") job.voiceCode = null;
  }

  conversation.subscribe(() => {
    const {turns, latest: now} = conversation;
    if ((now?.id ?? null) !== together.id) {
      const before = now ? [...together.earlier, together.id] : [];
      const crossedOut = (id) => turns.find((turn) => turn.id === id)?.crossedOut;
      const waiting = (listener) => before.filter((id) => !crossedOut(id) && waits(jobs.get(id), listener));
      // Who speaks over a voice that has begun chose to, and has read it.
      const cutOff = (job) => Boolean(job?.heard && job.state === "idle" && now && job.side === now.side && !now.replaces);
      const older = missed.map(({id, turns}) => ({id, turns: turns + (now?.replaces ? 0 : 1)})).filter(({id, turns}) => turns <= staysFor && !cutOff(jobs.get(id)));
      missed = now ? [...older, ...waiting(now.side).filter((id) => !cutOff(jobs.get(id))).map((id) => ({id, turns: 1}))].slice(-waitMost) : [];
      together = {id: now?.id ?? null, earlier: now ? waiting(otherSide(now.side)).slice(-waitMost) : []};
      allowVoices();
    }
    missed = missed.filter(({id}) => !turns.find((turn) => turn.id === id)?.crossedOut);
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

    /**
     * What a side missed, because it spoke before that was heard: list, oldest
     * first, with {id, failed, speaking}. state is idle, translating or failed,
     * with code and late as in of().
     */
    missed(side) {
      const list = missing().filter((job) => job.side === side);
      const failed = list.find(({state}) => state === "failed");
      return {state: list.some(({state}) => state === "translating") ? "translating" : failed ? "failed" : "idle",
        code: failed?.code ?? null, late: list.some(({late}) => late),
        list: list.map((job) => ({id: job.id, failed: job.state === "failed", speaking: Boolean(run?.list.includes(job))}))};
    },

    /**
     * Says to a side again what it sees. Without a rate, every second time in a
     * row is slower: who asks twice did not follow, and who asks three times may
     * want the usual speed back. Call it directly from a tap.
     */
    replay(side, {rate} = {}) {
      if (this.of(side).voice === null || talking()) return;
      const list = current().filter(({pieces}) => pieces.length);
      rate ??= list.at(-1).slow ? slowRate : 1;
      const slow = rate === 1 && list.every(({heard}) => heard); // the first time that it is heard is no replay
      for (const job of list) job.slow = slow;
      allowVoices(); // in this tap
      hush();
      if (!list[0].sounds[0]) voice.unlock(); // the tap would be over before it is here
      say(list, {rate, all: true});
    },

    /**
     * Says a text that is no turn, such as the introduction: {to, pieces, sounds},
     * with sounds [] at first. Give the same object again to use its sounds
     * again. It gets voiceCode, as in of(), and at, the piece that is spoken.
     * Whatever ends a translation's voice ends this. Call it directly from a tap.
     */
    tell(job) {
      watch();
      if (talking()) return;
      hush();
      if (!job.sounds[0]) voice.unlock();
      say([job], {all: true});
    },
    /** Whether it is saying that now, or fetching the voice for it. */
    tells: (job) => Boolean(run?.list.includes(job)),

    /** Tries again what could not be translated. Its tap lets the voice play. */
    retry(side) {
      const failed = [...missing(), ...current()].filter((job) => job.side === side && job.state === "failed");
      if (!failed.length) return;
      if (latest()) latest().silent = false;
      voice.unlock();
      for (const job of failed) work(job);
    },

    of(side) {
      const job = latest(), list = current();
      const warns = [...missing().filter((one) => one.side === side), ...list].some(({missingTimes, reasoned}) => missingTimes.length || reasoned);
      if (job?.side !== side) return {id: null, state: "idle", code: null, late: false, voice: null, voiceCode: null, slow: false, missingTimes: [], reasoned: false, warns};
      const spoken = list.filter(({pieces}) => pieces.length);
      const speaking = list.some((one) => run?.list.includes(one));
      const failed = list.find(({state}) => state === "failed");
      const state = list.some(({state}) => state === "translating") ? "translating" : failed ? "failed" : speaking ? "speaking" : "idle";
      const voiceCode = spoken.find(({voiceCode}) => voiceCode)?.voiceCode ?? null;
      const silent = state === "translating" || voiceCode === "no_voice"
        || spoken.every(({pieces, sounds}) => pieces.every((_, i) => sounds[i] === null));
      const itsTurnComes = !job.silent && !job.voiceCode && Boolean(nextMissed());
      const heard = speaking || itsTurnComes || (spoken.every(({heard}) => heard) && !voiceCode);
      return {id: job.id, state, code: failed?.code ?? null, late: list.some(({late}) => late), voiceCode, warns,
        slow: spoken.at(-1)?.slow ?? false,
        missingTimes: list.flatMap(({missingTimes}) => missingTimes), reasoned: list.some(({reasoned}) => reasoned),
        voice: silent ? null : heard ? "ready" : "wanted"};
    },
  };
}

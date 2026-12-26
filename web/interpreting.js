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

/**
 * of(side) is what a half shows about the latest turn:
 *   id       of the turn, or null
 *   state    idle, translating, speaking (from asking for the voice until it is
 *            over), or failed: there is no translation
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
  let run = null; // {job, ending}: what is being spoken
  let muted = false;
  let unmuting = 0;
  let watched = null;

  const talking = () => sides.some((side) => ["starting", "listening"].includes(listening.of(side).state));
  const latest = () => jobs.get(conversation.latest?.id);

  function start({id, side, text}) {
    watch();
    drop(id);
    for (const old of jobs.values()) old.sounds = []; // only the latest can be heard again
    const {languages, turns} = conversation;
    const turn = turns.find((turn) => turn.id === id);
    if (!turn || turn.crossedOut) return;
    const job = {id, side: otherSide(side), text, from: languages[side], to: languages[otherSide(side)], ending: new AbortController(),
      state: "translating", code: null, late: false, missingTimes: [], reasoned: false, pieces: [], sounds: [], heard: false, voiceCode: null, slow: false};
    jobs.set(id, job);
    // Someone corrected it. The old translation is wrong now.
    if (turn.original !== text || turn.translation) conversation.update(id, {original: text, translation: ""});
    work(job);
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
      return onChange();
    }
    if (signal.aborted) return;
    const {translation, pieces, missing_times: missingTimes, reasoned} = answer;
    Object.assign(job, {state: "idle", late: false, pieces, missingTimes: [...(missingTimes ?? []), ...(answer.missing_amounts ?? [])], reasoned: Boolean(reasoned)});
    conversation.update(id, {translation});
    if (!job.silent && job === latest() && !talking() && !document.hidden) say(job);
  }

  /** What was said before a turn. One that failed partway has no translation. */
  function before(id) {
    const {turns} = conversation;
    return turns.slice(0, turns.findIndex((turn) => turn.id === id))
      .filter(({original, translation, crossedOut}) => original && translation && !crossedOut)
      .slice(-context).map(({original, translation}) => ({text: original, translation}));
  }

  async function say(job, rate = 1) {
    hush();
    job.voiceCode = null;
    if (!mayHaveVoice(job.to)) {
      job.voiceCode = "no_voice";
      return onChange();
    }
    const mine = run = {job, ending: new AbortController()};
    const {signal} = mine.ending;
    onChange();
    const coming = fetchSounds(job, signal);
    try {
      for (const i of job.pieces.keys()) {
        // No waiting for a sound that is here: an iPhone may want it in the tap.
        const sound = job.sounds[i] === undefined ? await coming[i] : job.sounds[i];
        if (signal.aborted) return;
        if (!sound) continue;
        mute();
        job.heard = true;
        job.at = i;
        onChange();
        await voice.play(sound, rate);
        if (signal.aborted) return;
      }
    } catch (error) {
      if (signal.aborted) return;
      job.voiceCode = error.code ?? "internal";
      job.slow = rate < 1; // the same again
    }
    hush();
    onChange();
  }

  /** Asks for the sounds one after another, ahead of the voice. */
  function fetchSounds(job, signal) {
    const {sounds} = job;
    let last = Promise.resolve();
    return job.pieces.map((text, i) => {
      last = last.then(async () => {
        if (sounds[i] !== undefined) return sounds[i];
        const sound = await patiently(() => speak({text, language: job.to, signal}), {signal, lasts: patience.speak});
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
    if (run?.job === job) hush();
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

  conversation.subscribe(() => {
    for (const {id, crossedOut} of conversation.turns) if (crossedOut) drop(id);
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

    /**
     * Says the latest turn again to a side. Without a rate, every second time in
     * a row is slower: who asks twice did not follow, and who asks three times
     * may want the usual speed back. Call it directly from a tap.
     */
    replay(side, {rate} = {}) {
      const job = latest();
      if (job?.side !== side || job.state !== "idle" || talking()) return;
      rate ??= job.slow ? slowRate : 1;
      job.slow = rate === 1 && job.heard; // the first time that it is heard is no replay
      hush();
      if (!job.sounds[0]) voice.unlock(); // the tap would be over before it is here
      say(job, rate);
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
      say(job);
    },
    /** Whether it is saying that now, or fetching the voice for it. */
    tells: (job) => run?.job === job,

    /** Tries a failed translation again. Its tap lets the voice play. */
    retry(side) {
      const job = latest();
      if (job?.side !== side || job.state !== "failed") return;
      job.silent = false;
      voice.unlock();
      work(job);
    },

    of(side) {
      const job = latest();
      const warns = Boolean(job && (job.missingTimes.length || job.reasoned));
      if (job?.side !== side) return {id: null, state: "idle", code: null, late: false, voice: null, voiceCode: null, slow: false, missingTimes: [], reasoned: false, warns};
      const {id, code, late, voiceCode, slow, missingTimes, reasoned, pieces, sounds} = job;
      const speaking = run?.job === job;
      const silent = voiceCode === "no_voice" || pieces.every((_, i) => sounds[i] === null);
      const heard = speaking || (job.heard && !voiceCode);
      return {id, state: speaking ? "speaking" : job.state, code, late, voiceCode, slow, missingTimes, reasoned, warns,
        voice: silent ? null : heard ? "ready" : "wanted"};
    },
  };
}

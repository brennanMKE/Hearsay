// Listening to a turn (0017). The cases with microphone: true play a recorded
// clip into Chromium's fake microphone. The others give the page's listening
// module made-up sound directly, so they run in WebKit too.

import assert from "node:assert/strict";
import {speechSeconds} from "../clips.mjs";
import {prompt} from "../prompt.mjs";
import {said} from "../said.mjs";
import {failure} from "../standins.mjs";

const heard = (text) => ({status: 200, type: "application/json", body: JSON.stringify({text, language: "es"})});
const both = `${said.es.short} ${said.es.more}`;

const talk = (page, side) => page.locator(`.half[data-side=${side}] .talk`);
const words = (page, side) => page.locator(`.half[data-side=${side}] .words`);
const state = (page, side, wanted) => page.waitForFunction(([side, wanted]) =>
  document.querySelector(`.half[data-side=${side}] .talk`).dataset.state === wanted, [side, wanted], {timeout: 15_000});
const code = (page, side, wanted) => page.waitForFunction(([side, wanted]) =>
  (document.querySelector(`.half[data-side=${side}] .talk`).dataset.code ?? "") === wanted, [side, wanted], {timeout: 20_000});
const text = (page, side, wanted) => page.waitForFunction(([side, wanted]) =>
  document.querySelector(`.half[data-side=${side}] .words`).textContent === wanted, [side, wanted], {timeout: 15_000});
const recordings = (servers) => servers.requests.filter(({name}) => name === "earshot");
const until = async (done, what) => {
  for (let i = 0; i < 400; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};

/** Earshot answers with these texts, one for each recording. */
function hearing(servers, ...texts) {
  servers.earshot = () => {
    const next = texts.shift();
    return next ? heard(next) : failure(422, "no_speech");
  };
}

/** Runs in the page first: remembers each microphone that the page opens. */
function watchMicrophones() {
  const open = MediaDevices.prototype.getUserMedia;
  globalThis.tracks = [];
  MediaDevices.prototype.getUserMedia = async function (...wanted) {
    const stream = await open.apply(this, wanted);
    globalThis.tracks.push(...stream.getTracks());
    return stream;
  };
}
const microphones = (page) => page.evaluate(() => globalThis.tracks.map(({readyState}) => readyState));
const keepOpen = (page) => page.evaluate(async () => { (await import("/app.js")).listening.keepOpen = true; });

const withClip = {
  async "words appear at each pause, and the second tap ends the turn"({open, servers, shot}) {
    hearing(servers, said.es.short, said.es.more);
    const page = await open({hears: [1.5, "speech", 1.2, "speech", 20], before: watchMicrophones});
    assert.deepEqual(await microphones(page), [], "it asked for the microphone before a tap");
    await shot(page, "before");
    await talk(page, "top").click();
    await state(page, "top", "listening");
    assert.equal(await words(page, "top").textContent(), prompt("es", "speakNow"));
    assert.equal(await talk(page, "top").getAttribute("aria-label"), "Finish");
    assert.equal(await talk(page, "bottom").getAttribute("aria-label"), "Speak");
    // The ring follows the voice: small in the quiet, and larger with speech.
    const level = () => talk(page, "top").evaluate((e) => Number(e.style.getPropertyValue("--level")));
    assert.ok(await level() < .3, "the ring moves without a voice");
    await until(async () => await level() > .5, "a ring that moves with the voice");
    await shot(page, "listening-first-words");
    const box = await talk(page, "top").evaluate((e) => [e.scrollWidth - e.clientWidth, document.scrollingElement.scrollWidth - innerWidth]);
    assert.deepEqual(box, [0, 0]);

    await text(page, "top", said.es.short);
    await state(page, "top", "listening"); // still
    await shot(page, "listening-words");
    assert.equal(await words(page, "bottom").textContent(), "");
    await text(page, "top", both);
    await talk(page, "top").click();
    await state(page, "top", "idle");
    assert.equal(await words(page, "top").textContent(), both);
    assert.deepEqual(await microphones(page), ["ended"], "the microphone stays on between turns");

    const sent = recordings(servers);
    assert.equal(sent.length, 2);
    for (const {language, seconds, loudest} of sent) {
      assert.equal(language, "es");
      assert.ok(Math.abs(seconds - speechSeconds) < 1.2, `${seconds} s were sent`);
      assert.ok(loudest > .05, "silence was sent");
    }
  },

  async "a tap in the middle of a word sends what was said"({open, servers}) {
    hearing(servers, said.es.short);
    const page = await open({hears: [.5, "speech", 20], before: watchMicrophones});
    await talk(page, "top").click();
    await until(() => talk(page, "top").evaluate((e) => Number(e.style.getPropertyValue("--level")) > .5), "a voice");
    await page.waitForTimeout(500);
    await talk(page, "top").click();
    await text(page, "top", said.es.short);
    await state(page, "top", "idle");
    assert.ok(recordings(servers)[0].seconds < speechSeconds, "it went on listening after the tap");
  },

  async "3 seconds of quiet end a turn, and a shorter pause does not"({open, servers}) {
    hearing(servers, said.es.short, said.es.more);
    const page = await open({hears: [.5, "speech", 2, "speech", 20], before: watchMicrophones});
    await talk(page, "top").click();
    await text(page, "top", both);
    await state(page, "top", "listening");
    const from = Date.now(); // 0.6 s of the quiet are over
    await state(page, "top", "idle");
    const waited = (Date.now() - from) / 1000;
    assert.ok(waited > 1.5 && waited < 4, `${waited} s`);
    assert.deepEqual(await microphones(page), ["ended"]);
  },

  async "each half sends its own language"({open, servers}) {
    hearing(servers, said.ar.short, said.en.answer);
    const page = await open({hears: [.5, "speech", 20], pair: {top: "ar", bottom: "en"}, before: watchMicrophones});
    await talk(page, "top").click();
    await text(page, "top", said.ar.short);
    // The other half's button ends this turn, and starts nothing.
    await talk(page, "bottom").click();
    await state(page, "top", "idle");
    await state(page, "bottom", "idle");
    assert.deepEqual(await microphones(page), ["ended"]);
    await talk(page, "bottom").click();
    await text(page, "bottom", said.en.answer);
    assert.deepEqual(recordings(servers).map(({language}) => language), ["ar", "en"]);
    const turns = await page.evaluate(async () => (await import("/app.js")).conversation.turns.map(({side, original}) => [side, original]));
    assert.deepEqual(turns, [["top", said.ar.short], ["bottom", said.en.answer]]);
  },

  async "the other person takes over if nothing was said yet"({open, servers}) {
    hearing(servers, said.en.answer);
    const page = await open({hears: [2, "speech", 20], before: watchMicrophones});
    await talk(page, "top").click();
    await state(page, "top", "listening");
    await talk(page, "bottom").click();
    await state(page, "bottom", "listening");
    await state(page, "top", "idle");
    await text(page, "bottom", said.en.answer);
    assert.deepEqual(recordings(servers).map(({language}) => language), ["en"]);
  },

  async "a microphone that stays open is not heard between turns"({open, servers}) {
    hearing(servers, said.es.short, said.en.answer);
    const page = await open({hears: [1, "speech", 1.5], before: watchMicrophones}); // again and again
    await keepOpen(page);
    await talk(page, "top").click();
    await text(page, "top", said.es.short);
    await talk(page, "top").click();
    await state(page, "top", "idle");
    const sent = recordings(servers).length;
    assert.deepEqual(await microphones(page), ["live"]);
    await page.waitForTimeout(5000); // the voice speaks meanwhile
    assert.equal(recordings(servers).length, sent, "it sent what was said between turns");
    await talk(page, "bottom").click();
    await text(page, "bottom", said.en.answer);
    assert.deepEqual(await microphones(page), ["live"], "it opened another microphone");
    await page.locator(".clear").click();
    assert.deepEqual(await microphones(page), ["ended"], "the microphone is on without a conversation");
  },

  async "clear, closing and hiding turn the microphone off"({open, servers}) {
    for (const way of ["clear", "pagehide", "hidden"]) {
      for (const kept of [false, true]) {
        hearing(servers, said.es.short, said.es.more);
        const page = await open({hears: [.3, "speech", 1, "speech", 20], before: watchMicrophones});
        if (kept) await keepOpen(page);
        await talk(page, "top").click();
        await text(page, "top", said.es.short);
        if (way === "clear") await page.locator(".clear").click();
        else await page.evaluate((way) => {
          if (way === "pagehide") return dispatchEvent(new PageTransitionEvent("pagehide", {persisted: true}));
          Object.defineProperty(document, "hidden", {value: true, configurable: true});
          document.dispatchEvent(new Event("visibilitychange"));
        }, way);
        assert.deepEqual(await microphones(page), ["ended"], way);
        await state(page, "top", "idle");
        // What was said before the phone was put away is kept. The rest is gone.
        if (way === "hidden") assert.ok((await words(page, "top").textContent()).startsWith(said.es.short));
        else assert.equal(await words(page, "top").textContent(), prompt("es"));
        await page.context().close();
      }
    }
  },

  async "pause and resume leave out Hearsay's own voice"({open, servers, shot}) {
    hearing(servers, said.es.short);
    const page = await open({hears: [.3, "speech", 1, "speech", 20], before: watchMicrophones});
    await page.evaluate(async () => (await import("/app.js")).listening.pause());
    await talk(page, "top").click();
    await until(async () => (await microphones(page)).length === 1, "the microphone");
    await page.waitForTimeout(2600); // the first sentence
    assert.equal(await talk(page, "top").getAttribute("data-state"), "starting", "it says that it listens, but it does not");
    await shot(page, "starting");
    assert.equal(recordings(servers).length, 0);
    await page.evaluate(async () => (await import("/app.js")).listening.resume());
    await state(page, "top", "listening");
    await text(page, "top", said.es.short);
    assert.equal(recordings(servers).length, 1);
  },

  async "a server that is down does not make anyone repeat it"({open, servers, shot, allow}) {
    allow(/status of 503/);
    servers.earshot = () => failure(503, "unavailable");
    const page = await open({hears: [.3, "speech", 20]});
    await talk(page, "top").click();
    await code(page, "top", "down");
    await state(page, "top", "listening"); // the person may go on
    await talk(page, "top").click();
    await state(page, "top", "failed");
    await code(page, "top", "down");
    await shot(page, "failed");
    const length = recordings(servers)[0].seconds;
    const before = recordings(servers).length;
    hearing(servers, said.es.short);
    await page.evaluate(async () => (await import("/app.js")).listening.retry("top"));
    await text(page, "top", said.es.short);
    await state(page, "top", "idle");
    await code(page, "top", "");
    assert.deepEqual(recordings(servers).slice(before).map(({seconds}) => seconds), [length]);
  },
};
for (const run of Object.values(withClip)) run.microphone = true;

/**
 * Runs in the page: puts a made-up microphone into the listening module. Each
 * press opens it at once. hear(seconds, loud) is sound, with the seconds that
 * it takes counted but not waited for.
 */
function madeUp() {
  globalThis.makeListening = async (options = {}) => {
    // Whole addresses, as WebKit has no base for a path in this script.
    const {createConversation} = await import(`${origin}/conversation.js`);
    const {createListening} = await import(`${origin}/listening.js`);
    const conversation = createConversation({top: "es", bottom: "en"});
    const all = {conversation, finished: [], opened: 0, closed: 0, rate: options.rate ?? 16000};
    all.listening = createListening({
      conversation, ...options,
      onFinished: (turn) => all.finished.push(turn),
      async capture({signal, onBlock, onLost}) {
        all.opened++;
        signal.addEventListener("abort", () => { all.closed++; });
        Object.assign(all, {onBlock, onLost});
        return {sampleRate: all.rate, stop() {}};
      },
    });
    all.hear = (seconds, loud) => {
      for (let i = 0; i < Math.round(seconds * 50); i++) {
        // Speech has short gaps. Without them it counts as the noise of a fan.
        const level = loud && i % 20 < 17 ? .3 : .0005;
        all.onBlock(new Float32Array(all.rate / 50).map((_, n) => level * Math.sin(n + 1)));
      }
    };
    all.press = async (side) => {
      all.listening.press(side);
      await new Promise((next) => setTimeout(next)); // it is open now
    };
    all.until = async (done) => {
      for (let i = 0; i < 400 && !done(); i++) await new Promise((next) => setTimeout(next, 25));
      if (!done()) throw new Error("waited too long");
    };
    return all;
  };
}

const withoutClip = {
  async "the server's Content-Security-Policy has not been widened"({open}) {
    const page = await open();
    const policy = await page.evaluate(async () => (await fetch("/")).headers.get("Content-Security-Policy"));
    const allowed = Object.fromEntries(policy.split("; ").map((rule) => [rule.split(" ")[0], rule]));
    assert.equal(allowed["script-src"], "script-src 'self'");
    assert.equal(allowed["connect-src"], "connect-src 'self'");
    assert.equal(allowed["worker-src"], undefined);
  },

  async "a refused microphone is a code, and the next tap asks again"({open, shot}) {
    const page = await open({before: () => {
      globalThis.asked = 0;
      globalThis.problem = "NotAllowedError";
      MediaDevices.prototype.getUserMedia = async () => { globalThis.asked++; throw new DOMException("no", globalThis.problem); };
    }});
    assert.equal(await page.evaluate(() => globalThis.asked), 0);
    await talk(page, "bottom").click();
    await code(page, "bottom", "microphone_refused");
    await state(page, "bottom", "failed");
    assert.equal(await words(page, "bottom").textContent(), "Tap and speak");
    await shot(page, "refused");
    for (const [name, wanted] of [["NotFoundError", "microphone_missing"], ["NotReadableError", "microphone_busy"], ["Error", "microphone_failed"]]) {
      await page.evaluate((name) => { globalThis.problem = name; }, name);
      await talk(page, "bottom").click();
      await code(page, "bottom", wanted);
    }
    assert.equal(await page.evaluate(() => globalThis.asked), 4);
    // The other person's tap removes the old note.
    await talk(page, "top").click();
    await code(page, "bottom", "");
    await state(page, "bottom", "idle");
  },

  async "a turn ends by quiet, and the hook has its id, side and words"({open, servers}) {
    servers.hears = {text: said.es.short, language: "es"};
    const page = await open({before: madeUp});
    const got = await page.evaluate(async () => {
      const {listening, conversation, finished, hear, press, until, ...all} = await makeListening();
      const states = [];
      const note = () => states.push(listening.of("top").state);
      note();
      listening.press("top");
      note(); // before the microphone is open
      await new Promise((next) => setTimeout(next));
      note();
      hear(1, false);
      note();
      hear(2, true);
      hear(2.8, false); // not yet
      note();
      hear(.4, false);
      note();
      await until(() => finished.length);
      note();
      return {states, finished, turns: conversation.turns, quiet: (await import("/listening.js")).quietEnds};
    });
    assert.deepEqual(got.states, ["idle", "starting", "starting", "listening", "listening", "finishing", "idle"]);
    assert.equal(got.quiet, 3);
    assert.deepEqual(got.finished, [{id: got.turns[0].id, side: "top", text: said.es.short, ended: "quiet"}]);
  },

  async "nobody speaks"({open, servers}) {
    const page = await open({before: madeUp});
    const got = await page.evaluate(async () => {
      const {listening, conversation, finished, hear, press, until} = await makeListening();
      const states = [];
      const note = () => { const {state, code, canRetry} = listening.of("top"); states.push(`${state} ${code} ${canRetry}`); };
      await press("top");
      hear(9.5, false); // thinking is allowed
      note();
      hear(1, false);
      note();
      await press("top"); // tapped twice, with nothing said
      hear(1, false);
      listening.press("top");
      note();
      await press("top"); // a noise that has no words
      hear(1, true);
      hear(3.5, false);
      await until(() => listening.of("top").state === "failed");
      note();
      await press("top");
      note();
      return {states, turns: conversation.turns.length, finished};
    });
    const nothing = "failed nothing_heard false";
    assert.deepEqual(got, {states: ["listening null false", nothing, nothing, nothing, "starting null false"], turns: 0, finished: []});
    assert.equal(recordings(servers).length, 1);
  },

  async "a silent new microphone does not count as listening at first"({open}) {
    const page = await open({before: madeUp});
    const loud = await page.evaluate(async () => {
      const {listening, hear, press} = await makeListening();
      await press("top");
      hear(.02, false); // quiet, but not zero
      return listening.of("top").state;
    });
    assert.equal(loud, "listening");
    const silent = await page.evaluate(async () => {
      const all = await makeListening();
      const zeros = (blocks) => { for (let i = 0; i < blocks; i++) all.onBlock(new Float32Array(320)); };
      await all.press("top");
      zeros(40);
      const states = [all.listening.of("top").state];
      zeros(15); // a microphone may really be this quiet
      states.push(all.listening.of("top").state);
      return states;
    });
    assert.deepEqual(silent, ["starting", "listening"]);
  },

  async "turns stay in order when the first one takes longer"({open, servers}) {
    const answers = [];
    servers.earshot = () => new Promise((answer) => answers.push(answer));
    const page = await open({before: madeUp});
    await page.evaluate(async () => {
      const all = globalThis.all = await makeListening();
      await all.press("top");
      all.hear(1, true);
      all.listening.press("top");
      await all.press("bottom");
      all.hear(1, true);
      all.listening.press("bottom");
    });
    await until(() => answers.length === 1, "the first recording");
    await page.waitForTimeout(200);
    assert.equal(answers.length, 1, "it sent both at once");
    assert.deepEqual(await page.evaluate(() => ["top", "bottom"].map((side) => all.listening.of(side).state)), ["finishing", "finishing"]);
    answers[0](heard(said.es.short));
    await until(() => answers.length === 2, "the second recording");
    answers[1](heard(said.en.answer));
    const finished = await page.evaluate(async () => {
      await all.until(() => all.finished.length === 2);
      return all.finished.map(({side, text}) => [side, text]);
    });
    assert.deepEqual(finished, [["top", said.es.short], ["bottom", said.en.answer]]);
    assert.deepEqual(recordings(servers).map(({language}) => language), ["es", "en"]);
  },

  async "a failed turn does not hold up the next one"({open, servers, allow}) {
    allow(/status of 503/);
    servers.earshot = ({language}) => (language === "es" ? failure(503, "unavailable") : heard(said.en.answer));
    const page = await open({before: madeUp});
    const got = await page.evaluate(async () => {
      const {listening, finished, conversation, hear, press, until} = await makeListening();
      await press("top");
      hear(1, true);
      listening.press("top");
      await press("bottom");
      hear(1, true);
      listening.press("bottom");
      await until(() => finished.length);
      const failed = listening.of("top");
      await press("top"); // a new try, without the old sound
      return {finished: finished.map(({side}) => side), failed, after: listening.of("top")};
    });
    assert.deepEqual(got, {finished: ["bottom"],
      failed: {state: "failed", code: "down", id: null, canRetry: true, late: false}, after: {state: "starting", code: null, id: null, canRetry: false, late: false}});
  },

  async "without a network it is a code, and the sound is kept"({open, allow}) {
    allow(/Failed to load resource|ERR_|access control|network|Load/i);
    const page = await open({before: madeUp});
    await page.route("**/api/listen*", (route) => route.abort());
    const got = await page.evaluate(async () => {
      const {listening, hear, press, until} = await makeListening();
      await press("top");
      hear(1, true);
      listening.press("top");
      await until(() => listening.of("top").state === "failed");
      return listening.of("top");
    });
    assert.deepEqual(got, {state: "failed", code: "network", id: null, canRetry: true, late: false});
  },

  async "a microphone that goes away ends the turn"({open, servers}) {
    servers.hears = {text: said.es.short, language: "es"};
    const page = await open({before: madeUp});
    const got = await page.evaluate(async () => {
      const all = await makeListening();
      const {listening, finished, hear, press, until} = all;
      await press("top");
      all.onLost();
      const early = listening.of("top");
      await press("top");
      hear(1, true);
      all.onLost();
      await until(() => finished.length);
      const late = listening.of("top");
      await press("top");
      return {codes: [early.code, late.code], ended: finished[0].ended, opened: all.opened, state: listening.of("top").state};
    });
    assert.deepEqual(got, {codes: ["microphone_lost", "microphone_lost"], ended: "lost", opened: 3, state: "starting"});
  },

  async "an emptied conversation drops the sound and the work"({open, servers}) {
    let asked = 0;
    servers.earshot = () => { asked++; return new Promise(() => {}); }; // no answer
    const page = await open({before: madeUp});
    for (const keepOpen of [false, true]) {
      const got = await page.evaluate(async (keepOpen) => {
        const all = globalThis.all = await makeListening({keepOpen});
        await all.press("top");
        all.hear(1, true);
        all.listening.press("top");
        await all.press("bottom");
        all.hear(1, true);
        await new Promise((next) => setTimeout(next, 300)); // it is being sent
        all.conversation.empty();
        return {opened: all.opened, closed: all.closed, states: ["top", "bottom"].map((side) => all.listening.of(side).state)};
      }, keepOpen);
      const times = keepOpen ? 1 : 2;
      assert.deepEqual(got, {opened: times, closed: times, states: ["idle", "idle"]});
    }
    assert.equal(asked, 2);
    await page.waitForTimeout(300);
    assert.deepEqual(await page.evaluate(() => [all.finished, all.conversation.turns]), [[], []]);
  },

  async "a long turn is cut into pieces that the server takes"({open, servers}) {
    servers.hears = {text: said.es.short, language: "es"};
    const page = await open({before: madeUp});
    const ended = await page.evaluate(async () => {
      const {listening, finished, hear, press, until} = await makeListening({rate: 96000});
      await press("top");
      hear(121, true); // longer than a turn may be
      await until(() => finished.length);
      return finished.map(({ended}) => ended);
    });
    assert.deepEqual(ended, ["limit"]);
    const total = recordings(servers).reduce((sum, {seconds}) => sum + seconds, 0);
    assert.ok(Math.abs(total - 120) < .5, `${total} s were sent`);
    assert.ok(recordings(servers).every(({body}) => body.length < 4.01 * 1024 * 1024));
  },

  async "the screen stays on during a conversation"({open, say}) {
    const page = await open({before: () => {
      globalThis.locks = [];
      Object.defineProperty(navigator, "wakeLock", {configurable: true, value: {async request() {
        const lock = new EventTarget();
        lock.released = false;
        lock.release = async () => { lock.released = true; lock.dispatchEvent(new Event("release")); };
        globalThis.locks.push(lock);
        return lock;
      }}});
    }});
    const on = () => page.evaluate(() => globalThis.locks.map(({released}) => !released));
    assert.deepEqual(await on(), []);
    await talk(page, "top").click();
    await talk(page, "top").click();
    assert.deepEqual(await on(), [true]);
    // The browser lets go when the page is hidden.
    await page.evaluate(() => { globalThis.locks[0].release(); document.dispatchEvent(new Event("visibilitychange")); });
    assert.deepEqual(await on(), [false, true]);
    await say(page, "top", said.es.short, said.en.short);
    await page.locator(".clear").click();
    assert.deepEqual(await on(), [false, false]);
    await page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
    assert.deepEqual(await on(), [false, false], "it came back without a conversation");
  },

  async "a browser that can't keep the screen on works too"({open}) {
    for (const wakeLock of [undefined, "refuses"]) {
      const page = await open({before: wakeLock ? () => {
        Object.defineProperty(navigator, "wakeLock", {value: {request: () => Promise.reject(new DOMException("low battery", "NotAllowedError"))}});
      } : () => { Object.defineProperty(navigator, "wakeLock", {value: undefined}); }});
      await talk(page, "top").click();
      await page.waitForFunction(() => document.querySelector(".talk").dataset.state !== "idle");
    }
  },
};

export default {...withClip, ...withoutClip};

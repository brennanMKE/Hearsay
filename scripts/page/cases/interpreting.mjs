// Translating a finished turn and speaking it (0018). Most cases give the page a
// finished turn, so they run in WebKit too. The voice is silence of a known
// length, muted, and the page is watched as it plays it.

import assert from "node:assert/strict";
import {said, translations} from "../said.mjs";
import {failure, silence} from "../standins.mjs";

const talk = (page, side) => page.locator(`.half[data-side=${side}] .talk`);
const words = (page, side) => page.locator(`.half[data-side=${side}] .words`);
const again = (page, side) => page.locator(`.half[data-side=${side}] .again`);
const note = (page, side) => page.locator(`.half[data-side=${side}] .note`);
const sign = (page, side) => page.locator(`.half[data-side=${side}] .sign`);
const asked = (servers, name) => servers.requests.filter((request) => request.name === name && request.path !== "/v1/info");
const spoken = (servers) => asked(servers, "mouthpiece").map(({json}) => json.text);
const sound = (seconds) => ({status: 200, type: "audio/wav", body: silence(seconds)});
const heard = (text) => ({status: 200, type: "application/json", body: JSON.stringify({text, language: "es"})});
const translated = (more = {}) => ({json: {outcome: "translated", translation: said.en.short, pieces: [said.en.short], missing_times: [], reasoned: false, ...more}});
const until = async (done, what) => {
  for (let i = 0; i < 600; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};

/**
 * Runs in the page first. heard lists the sounds that were played, as {length,
 * at, over, rate, live}: over is ended or stopped, and live how many
 * microphones were open. The moment of silence for iPhones is not in it.
 */
function watchVoice() {
  globalThis.heard = [];
  globalThis.silences = 0;
  globalThis.elements = new Set();
  globalThis.tracks = [];
  const get = MediaDevices.prototype.getUserMedia;
  MediaDevices.prototype.getUserMedia = async function (...wanted) {
    const stream = await get.apply(this, wanted);
    tracks.push(...stream.getTracks());
    return stream;
  };
  const play = HTMLMediaElement.prototype.play;
  HTMLMediaElement.prototype.play = function () {
    if (globalThis.refusing) return Promise.reject(new DOMException("tap first", "NotAllowedError"));
    if (!elements.has(this)) {
      elements.add(this);
      let now;
      this.addEventListener("playing", () => {
        if (Math.abs(this.duration - .1) < .01) { now = undefined; silences++; return; }
        now = {length: Math.round(this.duration * 10) / 10, at: performance.now(), rate: this.playbackRate, live: tracks.filter(({readyState}) => readyState === "live").length};
        heard.push(now);
      });
      this.addEventListener("ended", () => over("ended"));
      const over = (over) => { if (now && !now.over) Object.assign(now, {over, until: performance.now()}); };
      this.stopped = () => over("stopped");
    }
    return play.call(this);
  };
  // Another sound may follow so soon that there is no event.
  const pause = HTMLMediaElement.prototype.pause;
  HTMLMediaElement.prototype.pause = function () {
    if (!this.paused) this.stopped?.();
    return pause.call(this);
  };
}
const played = (page) => page.evaluate(() => globalThis.heard);
const lengths = async (page) => (await played(page)).map(({length}) => length);
const states = (page, side) => page.evaluate(async (side) => (await import("/app.js")).interpreting.of(side), side);
const reaches = (page, side, wanted) => until(async () => (await states(page, side)).state === wanted, `${side} to be ${wanted}`);
/** The voice has started, and the page knows. */
const speaks = (page, count = 1) => until(async () => (await played(page)).length >= count, "the voice");
const isOver = (page, count = 1) => until(async () => (await played(page)).filter(({over}) => over === "ended").length >= count, "the end of the voice");

/** As if somebody had just said it. Returns the id of the turn. */
const finish = (page, side, text) => page.evaluate(async ({side, text}) => {
  const {conversation, interpreting} = await import("/app.js");
  const id = conversation.add(side, text);
  interpreting.start({id, side, text, ended: "tap"});
  return id;
}, {side, text});
const call = (page, name, ...given) => page.evaluate(async ({name, given}) => { (await import("/app.js")).interpreting[name](...given); }, {name, given});

const sentences = [said.en.short, said.en.answer, "Turn left at the corner."];
const three = {translation: sentences.join(" "), pieces: sentences};

const withClip = {
  async "a full turn each way, with the microphone closed while the voice speaks"({open, servers, shot}) {
    const texts = [said.ar.short, said.en.answer];
    servers.earshot = () => heard(texts.shift());
    servers.mouthpiece = () => sound(.5);
    const usual = servers.translator;
    let answer;
    servers.translator = (request) => new Promise((done) => { answer = () => done(usual(request)); });
    const page = await open({pair: {top: "ar", bottom: "en"}, hears: [.5, "speech", 20], before: watchVoice});

    await talk(page, "top").click();
    await until(async () => await words(page, "top").textContent() === said.ar.short, "the words");
    assert.equal(await note(page, "bottom").isVisible(), false);
    await talk(page, "top").click();
    await until(() => answer, "the question to the translator");
    assert.equal(await note(page, "bottom").getAttribute("aria-label"), "Translating…");
    assert.equal(await note(page, "bottom").isVisible(), true);
    assert.equal(await note(page, "top").isVisible(), false);
    await shot(page, "translating");
    answer();
    await speaks(page);
    assert.equal(await words(page, "bottom").textContent(), said.en.short);
    assert.equal(await words(page, "top").textContent(), said.ar.short);
    assert.equal(await note(page, "bottom").isVisible(), false);
    await isOver(page);

    answer = undefined;
    await talk(page, "bottom").click();
    await until(async () => await words(page, "bottom").textContent() === said.en.answer, "the answer");
    // No second tap: the quiet ends it, and the voice still works.
    await until(() => answer, "the second question");
    answer();
    await isOver(page, 2);
    assert.equal(await words(page, "top").textContent(), said.ar.answer);
    assert.deepEqual(asked(servers, "mouthpiece").map(({json}) => json.language), ["en", "ar"]);
    assert.deepEqual((await played(page)).map(({live}) => live), [0, 0], "a microphone was open");
    assert.equal(await page.evaluate(() => elements.size), 1, "it used more than one audio element");
    assert.ok(await page.evaluate(() => silences) >= 1, "nothing was played in the tap");
    // The first turn went along with the second.
    const prompt = asked(servers, "translator")[1].json.messages.map(({content}) => content).join("\n");
    assert.ok(prompt.includes(`${said.ar.short} => ${said.en.short}`));
  },

  async "an open microphone does not hear the voice, and a tap during it starts a turn"({open, servers, shot}) {
    servers.hears = {text: said.es.short, language: "es"};
    servers.mouthpiece = () => sound(4);
    const page = await open({hears: [.3, "speech", .8], before: watchVoice}); // again and again
    await page.evaluate(async () => { (await import("/app.js")).listening.keepOpen = true; });
    await talk(page, "top").click();
    await until(async () => await words(page, "top").textContent() !== "" && asked(servers, "earshot").length > 0 && (await states(page, "top")).id === null
      && (await page.evaluate(async () => (await import("/app.js")).conversation.turns.length)) === 1, "the words");
    await talk(page, "top").click();
    await speaks(page);
    const sent = asked(servers, "earshot").length;
    await page.waitForTimeout(2500); // the microphone hears speech all the time
    assert.equal(asked(servers, "earshot").length, sent, "it listened to itself");
    assert.equal((await played(page))[0].live, 1);
    await shot(page, "speaking");
    await talk(page, "bottom").click();
    assert.equal(await talk(page, "bottom").getAttribute("data-state"), "starting", "it listens while the voice still sounds");
    await until(async () => await talk(page, "bottom").getAttribute("data-state") === "listening", "listening");
    const [{over, until: end}] = await played(page);
    assert.equal(over, "stopped", "the voice goes on");
    assert.ok(await page.evaluate(() => performance.now()) - end >= 350, "it listened at once");
    assert.equal(await again(page, "bottom").isVisible(), false);
  },

  async "a tap during the voice stops it before the microphone opens"({open, servers}) {
    servers.mouthpiece = () => sound(4);
    const page = await open({hears: [.3, "speech", 20], before: watchVoice});
    await finish(page, "top", said.es.short);
    await speaks(page);
    await talk(page, "bottom").click();
    assert.equal((await played(page))[0].over, "stopped");
    await until(async () => await talk(page, "bottom").getAttribute("data-state") === "listening", "listening");
    assert.equal((await played(page)).length, 1);
  },
};
for (const run of Object.values(withClip)) run.microphone = true;

const withoutClip = {
  async "the pieces are spoken in order, and the next one is fetched meanwhile"({open, servers}) {
    let now = 0, most = 0;
    const arrived = [];
    servers.mouthpiece = async ({json}) => {
      most = Math.max(most, ++now);
      await new Promise((next) => setTimeout(next, 100));
      now--;
      arrived.push(json.text);
      return sound(.6 + sentences.indexOf(json.text) / 5);
    };
    const page = await open({before: watchVoice});
    await page.route("**/api/translate", (route) => route.fulfill(translated(three)));
    await finish(page, "top", said.es.short);
    await speaks(page);
    await until(() => arrived.length > 1, "the second piece");
    assert.equal((await played(page))[0].over, undefined, "it waited for the first to end");
    await isOver(page, 3);
    assert.deepEqual(await lengths(page), [.6, .8, 1]);
    assert.deepEqual(spoken(servers), sentences);
    assert.ok(most <= 2, `${most} at once`);
    assert.equal(await page.evaluate(() => elements.size), 1);
    await reaches(page, "bottom", "idle");
  },

  async "the replay button says it again from memory, on the half that heard it"({open, servers, shot}) {
    servers.mouthpiece = () => sound(.5);
    const page = await open({before: watchVoice});
    await finish(page, "top", said.es.short);
    await isOver(page);
    await reaches(page, "bottom", "idle");
    await shot(page, "replay");
    assert.equal(await again(page, "top").isVisible(), false);
    assert.equal(await again(page, "bottom").getAttribute("data-wanted"), null);
    await page.getByRole("button", {name: "Hear it again"}).click();
    await isOver(page, 2);
    await call(page, "replay", "bottom", {rate: .8});
    await isOver(page, 3);
    assert.deepEqual((await played(page)).map(({rate}) => rate), [1, 1, .8]);
    assert.equal(spoken(servers).length, 1, "it asked for the sound again");
    await page.locator(".clear").click();
    assert.equal(await again(page, "bottom").isVisible(), false);
    await call(page, "replay", "bottom");
    assert.equal((await played(page)).length, 3);
  },

  async "a voice that the browser refuses waits for a tap"({open, servers, shot}) {
    servers.mouthpiece = () => sound(.5);
    const page = await open({before: watchVoice});
    await page.evaluate(() => { globalThis.refusing = true; });
    await finish(page, "top", said.es.short);
    await until(async () => (await states(page, "bottom")).voiceCode === "refused", "the refusal");
    assert.equal(await words(page, "bottom").textContent(), said.en.short);
    assert.equal(await again(page, "bottom").getAttribute("data-wanted"), "");
    await shot(page, "refused-voice");
    await page.evaluate(() => { globalThis.refusing = false; });
    await again(page, "bottom").click();
    await isOver(page);
    await until(async () => (await states(page, "bottom")).voice === "ready", "the end");
    assert.equal((await states(page, "bottom")).voiceCode, null);
    assert.equal(spoken(servers).length, 1);
  },

  async "without a voice there is text and no error"({open, servers}) {
    const page = await open({before: watchVoice, prepare: (page) => page.route("**/api/languages", (route) => route.fulfill({
      json: {languages: [{code: "en", voices: []}, {code: "es", voices: ["female"]}], voices_known: true},
    }))});
    await page.waitForLoadState("networkidle");
    await finish(page, "top", said.es.short);
    await until(async () => (await states(page, "bottom")).voiceCode, "the end");
    const {state, code, voice, voiceCode} = await states(page, "bottom");
    assert.deepEqual({state, code, voice, voiceCode}, {state: "idle", code: null, voice: null, voiceCode: "no_voice"});
    assert.equal(await words(page, "bottom").textContent(), said.en.short);
    for (const mark of [again, note, sign]) assert.equal(await mark(page, "bottom").isVisible(), false);
    assert.deepEqual(spoken(servers), [], "it asked for a voice that is not there");
  },

  async "voices that are not known are asked for again"({open}) {
    let known = false, times = 0;
    const page = await open({before: watchVoice, prepare: (page) => page.route("**/api/languages", (route) => {
      times++;
      return route.fulfill({json: {languages: ["en", "es"].map((code) => ({code, voices: []})), voices_known: known}});
    })});
    await page.route("**/api/speak", (route) => route.fulfill({json: {outcome: "no_voice"}}));
    let tried = 0;
    page.on("request", (request) => { if (request.url().endsWith("/api/speak")) tried++; });
    await until(() => times === 1, "the first question");
    known = true;
    for (const [asks, tries] of [[2, 1], [2, 1]]) { // the second time it knows
      const answered = times < asks && page.waitForResponse("**/api/languages");
      await finish(page, "top", said.es.short);
      await until(async () => (await states(page, "bottom")).voiceCode === "no_voice", "the end");
      await answered;
      assert.deepEqual([times, tried], [asks, tries]);
    }
  },

  async "late answers after clear, another pair or closing do nothing"({open}) {
    const page = await open({before: watchVoice});
    await page.evaluate(() => {
      const ask = fetch;
      globalThis.fetch = (path, options) => { globalThis.asking = options?.signal; return ask(path, options); };
    });
    let held;
    const hold = (route) => { held = route; };
    const ways = {
      clear: () => page.locator(".clear").click(),
      pair: () => page.evaluate(async () => {
        const {conversation} = await import("/app.js");
        conversation.setLanguages({top: conversation.languages.top === "es" ? "ar" : "es", bottom: "en"});
      }),
      closing: () => page.evaluate(() => { dispatchEvent(new PageTransitionEvent("pagehide", {persisted: true})); }),
    };
    for (const [way, empty] of Object.entries(ways)) {
      for (const step of ["translate", "speak"]) {
        held = undefined;
        await page.unrouteAll();
        await page.route("**/api/translate", step === "translate" ? hold : (route) => route.fulfill(translated()));
        await page.route("**/api/speak", hold);
        await finish(page, "top", said.es.short);
        await until(() => held, step);
        await empty();
        assert.equal(await page.evaluate(() => asking.aborted), true, `it did not hang up: ${way} during ${step}`);
        await held.fulfill(step === "translate" ? translated() : {contentType: "audio/wav", body: silence(.5)}).catch(() => {});
        await page.waitForTimeout(100);
        assert.equal((await states(page, "bottom")).state, "idle", way);
        assert.equal(await words(page, "bottom").textContent(), "Tap and speak", `${way} during ${step}`);
        assert.equal(await note(page, "bottom").isVisible(), false);
      }
    }
    assert.deepEqual(await played(page), []);
    // And a voice that is speaking.
    await page.unrouteAll();
    await page.route("**/api/translate", (route) => route.fulfill(translated()));
    await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(5)}));
    await finish(page, "top", said.es.short);
    await speaks(page);
    await page.locator(".clear").click();
    await until(async () => (await played(page))[0].over === "stopped", "the voice to stop");
  },

  async "hiding the page stops the voice, and nothing speaks while it is hidden"({open, servers}) {
    servers.mouthpiece = () => sound(4);
    const page = await open({before: watchVoice});
    await finish(page, "top", said.es.short);
    await speaks(page);
    await page.evaluate(() => {
      Object.defineProperty(document, "hidden", {value: true, configurable: true});
      document.dispatchEvent(new Event("visibilitychange"));
    });
    await until(async () => (await played(page))[0].over === "stopped", "the voice to stop");
    await finish(page, "top", said.es.short);
    // Below the first one, which was not heard to its end.
    await until(async () => await words(page, "bottom").textContent() === said.en.short + said.en.short, "the translation");
    await page.waitForTimeout(200);
    assert.equal((await played(page)).length, 1);
    assert.equal((await states(page, "bottom")).voice, "wanted");
  },

  async "a turn after a tap is translated but not spoken over it"({open}) {
    const page = await open({before: watchVoice});
    let held;
    await page.route("**/api/translate", (route) => { held = route; });
    await finish(page, "top", said.es.short);
    await until(() => held, "the question");
    await call(page, "stop"); // as a talk button does
    await held.fulfill(translated());
    await until(async () => await words(page, "bottom").textContent() === said.en.short, "the translation");
    await page.waitForTimeout(200);
    assert.deepEqual(await played(page), []);
    assert.equal(await again(page, "bottom").getAttribute("data-wanted"), "");
  },

  async "the last turns go along, but not crossed out or without a translation"({open, say, servers}) {
    const page = await open({before: watchVoice});
    await say(page, "top", "Uno.", "One."); // too long ago
    for (const [original, translation] of [["Dos.", "Two."], ["Tres.", "Three."], ["Cuatro.", "Four."]]) await say(page, "top", original, translation);
    await say(page, "top", "A medias.", "");
    const crossed = await say(page, "top", "Mal.", "Wrong.");
    await say(page, "bottom", "Five.", "Cinco.");
    await page.evaluate(async (id) => (await import("/app.js")).conversation.crossOut(id), crossed);
    const [request] = await Promise.all([page.waitForRequest("**/api/translate"), finish(page, "top", said.es.short)]);
    assert.deepEqual(request.postDataJSON(), {text: said.es.short, from: "es", to: "en", earlier: [
      {text: "Dos.", translation: "Two."}, {text: "Tres.", translation: "Three."}, {text: "Cuatro.", translation: "Four."}, {text: "Five.", translation: "Cinco."},
    ]});
    await until(() => spoken(servers).length === 1, "the voice");
  },

  async "a failed translation is a code, is not spoken, and can be tried again"({open, servers, allow, shot}) {
    allow(/status of (401|403|418|429|502|503)/);
    const page = await open({before: watchVoice});
    // The real server says this one: the model answers in Arabic, twice.
    servers.translator = () => ({status: 200, type: "application/json",
      body: JSON.stringify({choices: [{message: {content: said.ar.answer}, finish_reason: "stop"}]})});
    await finish(page, "top", said.es.short);
    await reaches(page, "bottom", "failed");
    assert.equal((await states(page, "bottom")).code, "wrong_language");
    assert.equal(await words(page, "top").textContent(), said.es.short);
    assert.equal(await words(page, "bottom").textContent(), said.es.short, "the original is not shown");
    assert.equal(await words(page, "bottom").getAttribute("lang"), "es");
    assert.equal(await note(page, "bottom").isVisible(), false);
    await shot(page, "not-translated");
    for (const [status, code] of [[401, "sign_in"], [403, "not_allowed"], [429, "limit"], [418, "new_code"]]) {
      await page.route("**/api/translate", (route) => route.fulfill({status, json: {error: {code}}}));
      await call(page, "retry", "bottom");
      await until(async () => (await states(page, "bottom")).code === code, code);
      await page.unrouteAll();
    }
    assert.deepEqual(spoken(servers), []);
    servers.translator = () => ({status: 200, type: "application/json",
      body: JSON.stringify({choices: [{message: {content: translations.get(said.es.short)}, finish_reason: "stop"}]})});
    await page.locator(".half[data-side=bottom]").getByRole("button", {name: "Try again"}).click();
    await until(async () => await words(page, "bottom").textContent() === said.en.short, "the translation");
    assert.equal(await words(page, "bottom").getAttribute("lang"), "en");
    await until(() => spoken(servers).length === 1, "the voice");
  },

  async "a voice that fails leaves the text, and a tap fetches the rest"({open, servers, allow}) {
    allow(/status of 503/);
    let works = false;
    servers.mouthpiece = ({json}) => (works || json.text === sentences[0] ? sound(.5) : failure(503, "unavailable"));
    const page = await open({before: watchVoice});
    await page.route("**/api/translate", (route) => route.fulfill(translated(three)));
    await finish(page, "top", said.es.short);
    await until(async () => (await states(page, "bottom")).voiceCode === "down", "the failure");
    assert.equal((await played(page)).length, 1);
    assert.equal(await words(page, "bottom").textContent(), three.translation);
    assert.equal(await again(page, "bottom").getAttribute("data-wanted"), "");
    works = true;
    const before = spoken(servers).length;
    await again(page, "bottom").click();
    await isOver(page, 4);
    assert.deepEqual(spoken(servers).slice(before), sentences.slice(1), "it asked for the first one again");
  },

  async "a warning is visible on both halves"({open, shot}) {
    for (const [name, more] of [["times", {missing_times: ["8:45"]}], ["amounts", {missing_amounts: ["15000"]}], ["reasoned", {reasoned: true}]]) {
      const page = await open({width: 320, height: 568, before: watchVoice});
      await page.route("**/api/translate", (route) => route.fulfill(translated(more)));
      await finish(page, "top", said.es.short);
      await until(async () => await words(page, "bottom").textContent() === said.en.short, "the translation");
      for (const side of ["top", "bottom"]) assert.equal(await sign(page, side).isVisible(), true, `${name} ${side}`);
      assert.equal(await words(page, "top").textContent(), said.es.short);
      assert.equal(await sign(page, "bottom").getAttribute("aria-label"), "This may be wrong");
      assert.deepEqual((await states(page, "bottom")).missingTimes, more.missing_times ?? more.missing_amounts ?? []);
      // The most that the bar has to hold, on the smallest phone.
      const {right, left, talk} = await page.evaluate(() => {
        const button = document.querySelector(".half[data-side=bottom] .again");
        button.dataset.wanted = "";
        const box = (name) => document.querySelector(`.half[data-side=bottom] .${name}`).getBoundingClientRect();
        return {right: box("again").right, left: box("sign").left, talk: box("talk").right};
      });
      assert.ok(right <= 320 && left >= talk, `${talk} ${left} ${right}`);
      await shot(page, `warning-${name}`);
    }
  },

  async "a corrected text is translated again, and a crossed-out one is dropped"({open}) {
    const page = await open({before: watchVoice});
    await page.route("**/api/translate", (route) => {
      const {text} = route.request().postDataJSON();
      const translation = translations.get(text);
      return route.fulfill(translated({translation, pieces: [translation]}));
    });
    await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(4)}));
    const id = await finish(page, "top", said.es.long);
    await speaks(page);
    await call(page, "start", {id, side: "top", text: said.es.short});
    await speaks(page, 2);
    assert.equal((await played(page))[0].over, "stopped");
    assert.deepEqual([await words(page, "top").textContent(), await words(page, "bottom").textContent()], [said.es.short, said.en.short]);
    await page.evaluate(async (id) => (await import("/app.js")).conversation.crossOut(id), id);
    await until(async () => (await played(page))[1].over === "stopped", "the voice to stop");
    assert.equal((await states(page, "bottom")).voice, null);
  },
};

export default {...withClip, ...withoutClip};

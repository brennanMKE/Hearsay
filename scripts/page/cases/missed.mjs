// The listener speaks before they heard the last sentence (0039). They see it
// when it is there, and hear it before the other person hears the answer. The
// voice is silence, as in interpreting.mjs.

import assert from "node:assert/strict";
import {said, translations} from "../said.mjs";
import {box, checkControls, cross, finish, pairs, part, serve, small, states, stop, until, words} from "./mistakes.mjs";

const usual = {width: 390, height: 844};
const lines = (page, side) => words(page, side).locator(".sentence").allTextContents();
const others = (page, side) => words(page, side).locator("[data-other]").allTextContents();
const shows = (page, side, wanted, what = "the sentences") => until(async () => JSON.stringify(await lines(page, side)) === JSON.stringify(wanted), what);
const problem = (page, side) => part(page, side, "problem");
const missed = (page, side) => page.evaluate(async (side) => (await import("/app.js")).interpreting.missed(side), side);

const back = {...Object.fromEntries(translations), [said.en.answer]: said.es.answer, [said.en.more]: said.es.more, [said.en.times]: said.es.times, [said.es.times]: said.en.times};
const translated = ({text}) => ({translation: back[text], pieces: [back[text]]});

/** Like serve, but each translation waits until answer(text), and those in fails get an error. */
async function serveSlowly(page, {seconds = .3, more = translated} = {}) {
  const waiting = {}, fails = new Set();
  const all = await serve(page, {seconds, more, hold: ({text}) => new Promise((done) => { waiting[text] = done; })});
  await page.route("**/api/translate", async (route) => {
    const {text} = route.request().postDataJSON();
    if (!fails.has(text)) return route.fallback();
    await new Promise((done) => { waiting[text] = done; });
    await route.fulfill({status: 502, json: {error: {code: "wrong_language"}}}).catch(() => {});
  });
  const answer = async (text) => {
    await until(() => waiting[text], "a question");
    const done = waiting[text];
    delete waiting[text];
    done();
  };
  return {...all, answer, fails};
}

/** As if a side were speaking, or null for nobody. WebKit has no microphone here. */
const speaking = (page, side, id = null) => page.evaluate(async ({side, id}) => {
  const {listening} = await import("/app.js");
  globalThis.usualOf ??= listening.of;
  listening.of = (one) => (one === side ? {state: "listening", code: null, id, canRetry: false, late: false} : usualOf(one));
}, {side, id});

/** One person speaks, and the other one answers before the translation. */
async function answerEarly(page, first = said.es.short, second = said.en.answer) {
  await finish(page, "top", first);
  await stop(page); // as the talk button does
  return finish(page, "bottom", second);
}

const cases = {
  async "a translation that arrives while the listener speaks is seen at once, and heard before the answer"({open, shot}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page);
    await finish(page, "top", said.es.short);
    await stop(page);
    const id = await page.evaluate(async (text) => (await import("/app.js")).conversation.add("bottom", text), said.en.answer);
    await speaking(page, "bottom", id);
    assert.deepEqual(await lines(page, "bottom"), [said.en.answer]);
    await answer(said.es.short);
    await shows(page, "bottom", [said.en.short, said.en.answer]);
    assert.deepEqual(await others(page, "bottom"), [said.en.short]);
    assert.equal(await words(page, "bottom").locator("[data-other] use").getAttribute("href"), "#voice");
    assert.equal(await words(page, "bottom").getAttribute("lang"), "en");
    await shot(page, "missed-speaking");
    await page.waitForTimeout(300);
    assert.deepEqual(spoken, [], "it spoke over somebody");
    await speaking(page, null);
    await page.evaluate(async ({id, text}) => (await import("/app.js")).interpreting.start({id, side: "bottom", text}), {id, text: said.en.answer});
    await until(() => spoken.length === 1, "the missed one, before the answer is translated");
    assert.deepEqual(spoken, [said.en.short]);
    await shows(page, "bottom", [said.en.answer], "the missed one to go once it was heard");
    await answer(said.en.answer);
    await until(() => spoken.length === 2, "the answer");
    assert.deepEqual(spoken, [said.en.short, said.es.answer]);
    await shows(page, "top", [said.es.answer]);
  },

  async "a translation that arrives after the answer is still heard first"({open, shot}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page, {seconds: 1});
    await answerEarly(page);
    await answer(said.en.answer);
    await shows(page, "top", [said.es.answer]);
    await page.waitForTimeout(300);
    assert.deepEqual(spoken, [], "the answer came first");
    assert.equal((await states(page, "top")).voice, "ready", "it asks for a tap, though its turn comes");
    await answer(said.es.short);
    await until(() => spoken.length === 1, "the missed one");
    await until(async () => await words(page, "bottom").locator("[data-other][data-speaking]").count() === 1, "the mark of the voice");
    assert.deepEqual(await lines(page, "bottom"), [said.en.short, said.en.answer]);
    await shot(page, "missed-spoken");
    await until(() => spoken.length === 2, "the answer");
    assert.deepEqual(spoken, [said.en.short, said.es.answer]);
    assert.deepEqual(await lines(page, "bottom"), [said.en.answer]);
    // The replay is about the latest turn.
    await until(async () => (await states(page, "top")).state === "idle", "the end");
    assert.equal((await states(page, "bottom")).voice, null);
  },

  async "a missed sentence that can't be translated gives way, and one tap tries it again"({open, allow, shot}) {
    allow(/status of 502/);
    for (const [name, viewport] of Object.entries({small, usual})) {
      const page = await open(viewport);
      const {spoken, answer, fails} = await serveSlowly(page);
      fails.add(said.es.short);
      await answerEarly(page);
      await answer(said.en.answer);
      await answer(said.es.short);
      await answer(said.es.short); // it asks once more by itself
      await until(() => spoken.length === 1, "the answer");
      assert.deepEqual(spoken, [said.es.answer]);
      assert.equal(await problem(page, "bottom").getAttribute("data-message"), "notTranslated");
      assert.equal(await problem(page, "top").isVisible(), false, "the other half shows something newer");
      assert.deepEqual(await lines(page, "bottom"), [said.es.short, said.en.answer], "its original, and the answer");
      assert.equal(await words(page, "bottom").locator("[data-other][data-failed]").getAttribute("lang"), "es");
      await checkControls(page);
      const [outer, original] = [await box(part(page, "bottom", "speech")), await box(words(page, "bottom").locator("[data-failed]"))];
      assert.ok(original.top >= outer.top - 1 && original.bottom <= outer.bottom + 1, "the message seems to be about the answer");
      await shot(page, `missed-failed-${name}`);
      fails.clear();
      await problem(page, "bottom").getByRole("button").click();
      await answer(said.es.short);
      await until(() => spoken.length === 2, "the missed one");
      assert.equal(spoken[1], said.en.short);
      assert.equal(await problem(page, "bottom").isVisible(), false);
      await shows(page, "bottom", [said.en.answer]);
    }
  },

  async "a missed sentence whose voice fails does not hold up the answer"({open, allow}) {
    allow(/status of 502/);
    const page = await open();
    const {spoken} = await serve(page, {more: translated});
    await page.route("**/api/speak", (route) => (route.request().postDataJSON().text === said.en.short
      ? route.fulfill({status: 502, json: {error: {code: "internal"}}}) : route.fallback()));
    await answerEarly(page);
    await until(() => spoken.length === 1, "the answer");
    assert.deepEqual(spoken, [said.es.answer]);
    assert.deepEqual(await lines(page, "bottom"), [said.en.short, said.en.answer], "it can't be read either");
  },

  async "crossing out is about the latest, and what was crossed out is not missed"({open}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page);
    await answerEarly(page);
    await cross(page, "bottom").click(); // the answer
    await answer(said.es.short);
    await until(() => spoken.length === 1, "the missed one");
    assert.deepEqual(spoken, [said.en.short]);
    assert.deepEqual(await words(page, "bottom").locator("[data-crossed]").allTextContents(), [said.en.answer]);
    await shows(page, "bottom", [said.en.answer]);
    // One that is crossed out before the answer does not come.
    await finish(page, "top", said.es.more);
    await cross(page, "top").click();
    await stop(page);
    await finish(page, "bottom", said.en.times);
    await answer(said.en.times);
    await until(() => spoken.length === 2, "the second answer");
    assert.deepEqual(await lines(page, "bottom"), [said.en.times]);
    assert.deepEqual(spoken, [said.en.short, said.es.times]);
  },

  async "a correction of the answer keeps the missed sentence"({open}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page);
    await answerEarly(page);
    for (const text of [said.en.more, said.en.times]) {
      await page.evaluate(async (text) => {
        const {conversation, interpreting} = await import("/app.js");
        const replaces = conversation.latest.id;
        conversation.crossOut(replaces);
        interpreting.start({id: conversation.add("bottom", text, {replaces}), side: "bottom", text});
      }, text);
    }
    await answer(said.es.short);
    await until(() => spoken.length === 1, "the missed one");
    await answer(said.en.times);
    await until(() => spoken.length === 2, "the answer");
    assert.deepEqual(spoken, [said.en.short, said.es.times]);
  },

  async "three quick turns are heard in the order in which they were said"({open, shot}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page);
    await answerEarly(page);
    await stop(page);
    await finish(page, "top", said.es.more);
    await answer(said.es.more);
    await answer(said.en.answer);
    await shows(page, "top", [said.es.answer, said.es.more]);
    assert.deepEqual(await others(page, "top"), [said.es.answer]);
    assert.deepEqual(spoken, []);
    await shot(page, "missed-three");
    await answer(said.es.short);
    await until(() => spoken.length === 3, "all of them");
    assert.deepEqual(spoken, [said.en.short, said.es.answer, said.en.more]);
    await until(async () => (await states(page, "bottom")).state === "idle", "the end");
    assert.deepEqual([await lines(page, "top"), await lines(page, "bottom")], [[said.es.more], [said.en.more]]);
  },

  async "who cuts the voice off to answer does not hear the rest of it"({open}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page, {seconds: 2});
    await finish(page, "top", said.es.short);
    await answer(said.es.short);
    await until(() => spoken.length === 1, "the voice");
    await until(async () => (await states(page, "bottom")).voice === "ready", "the voice to begin");
    await page.waitForTimeout(200);
    await stop(page);
    await finish(page, "bottom", said.en.answer);
    assert.deepEqual(await lines(page, "bottom"), [said.en.answer]);
    await answer(said.en.answer);
    await until(() => spoken.length === 2, "the answer");
    assert.deepEqual(spoken, [said.en.short, said.es.answer]);
  },

  async "a missed sentence is given up after two turns"({open}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page);
    await answerEarly(page);
    await stop(page);
    await finish(page, "top", said.es.more);
    assert.equal((await missed(page, "bottom")).list.length, 1);
    await stop(page);
    await finish(page, "bottom", said.en.times);
    assert.equal((await missed(page, "bottom")).list.length, 1, "only the newer one");
    await answer(said.es.short);
    for (const text of [said.en.answer, said.es.more, said.en.times]) await answer(text);
    await until(() => spoken.length === 3, "the others");
    assert.deepEqual(spoken, [said.es.answer, said.en.more, said.es.times]);
  },

  async "emptying the conversation ends a missed sentence"({open}) {
    const page = await open();
    const {spoken, answer} = await serveSlowly(page, {seconds: 3});
    await answerEarly(page);
    await answer(said.es.short);
    await until(() => spoken.length === 1, "the voice");
    await page.locator(".clear").click();
    assert.deepEqual((await missed(page, "bottom")).list, []);
    assert.equal(await words(page, "bottom").textContent(), "Tap and speak");
    // And before its translation is there.
    await answerEarly(page, said.es.more, said.en.times);
    await page.locator(".clear").click();
    await answer(said.es.more);
    await answer(said.en.times);
    await page.waitForTimeout(300);
    assert.equal(spoken.length, 1);
    assert.equal(await words(page, "bottom").textContent(), "Tap and speak");
  },

  async "a missed sentence is there while a real turn goes on"({open, servers}) {
    servers.hears = {text: said.en.answer, language: "en"};
    const page = await open({hears: [.3, "speech", 20]});
    const {spoken, answer} = await serveSlowly(page);
    await finish(page, "top", said.es.short);
    await part(page, "bottom", "talk").click();
    await shows(page, "bottom", [said.en.answer], "the words");
    await answer(said.es.short);
    await shows(page, "bottom", [said.en.short, said.en.answer]);
    assert.deepEqual(spoken, []);
    await part(page, "bottom", "talk").click();
    await answer(said.en.answer);
    await until(() => spoken.length === 2, "both");
    assert.deepEqual(spoken, [said.en.short, said.es.answer]);
  },
};
cases["a missed sentence is there while a real turn goes on"].microphone = true;

for (const [pairName, pair] of Object.entries(pairs)) {
  for (const [phoneName, viewport] of Object.entries({small, usual})) {
    cases[`a missed sentence has its place, ${pairName}, ${phoneName} phone`] = async ({open, shot}) => {
      const page = await open({...viewport, pair});
      const [first, second] = [said[pair.top].times, said[pair.bottom].answer];
      const now = {[first]: said[pair.bottom].times, [second]: said[pair.top].answer};
      await serve(page, {seconds: 20, more: ({text}) => ({translation: now[text], pieces: [now[text]], missing_times: ["8:45"]})});
      await answerEarly(page, first, second);
      await shows(page, "bottom", [now[first], second]);
      await until(async () => await words(page, "bottom").locator("[data-speaking]").count() === 1, "the voice");
      assert.equal(await part(page, "bottom", "sign").isVisible(), true, "no warning");
      await checkControls(page);
      const speech = part(page, "bottom", "speech");
      assert.equal(await speech.evaluate((e) => e.scrollTop), 0, "it does not begin with what was missed");
      await shot(page, `missed-${pairName}-${phoneName}`);
      await page.locator(".turn").click();
      for (const side of ["top", "bottom"]) for (let i = 0; i < 2; i++) await part(page, side, "size").click();
      await checkControls(page);
      await shot(page, `missed-${pairName}-${phoneName}-largest-turned`);
    };
  }
}

export default cases;

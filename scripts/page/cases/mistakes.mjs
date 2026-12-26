// Seeing a mistake and crossing it out, and two sentences in a row (0019). The
// voice is silence, as in interpreting.mjs.

import assert from "node:assert/strict";
import {said, translations} from "../said.mjs";
import {silence} from "../standins.mjs";
import {checkLayout} from "./screen.mjs";

export const small = {width: 320, height: 568};
const phones = {small, usual: {width: 390, height: 844}, sideways: {width: 844, height: 390}, "small sideways": {width: 568, height: 320}};
export const pairs = {"es-en": {top: "es", bottom: "en"}, "ar-en": {top: "ar", bottom: "en"}, "en-ar": {top: "en", bottom: "ar"}};

export const part = (page, side, name) => page.locator(`.half[data-side=${side}] .${name}`);
export const words = (page, side) => part(page, side, "words");
export const cross = (page, side) => part(page, side, "cross");
const again = (page, side) => part(page, side, "again");
export const crossed = (page, side) => words(page, side).locator("[data-crossed]").allTextContents();
const bold = (page, side) => words(page, side).locator("b").allTextContents();
export const states = (page, side) => page.evaluate(async (side) => (await import("/app.js")).interpreting.of(side), side);
export const until = async (done, what) => {
  for (let i = 0; i < 400; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};
export const box = (locator) => locator.evaluate((e) => { const {left, top, right, bottom} = e.getBoundingClientRect(); return {left, top, right, bottom}; });
export const apart = (a, b) => a.right <= b.left + .5 || b.right <= a.left + .5 || a.bottom <= b.top + .5 || b.bottom <= a.top + .5;

/** As if somebody had just said it. */
export const finish = (page, side, text) => page.evaluate(async ({side, text}) => {
  const {conversation, interpreting} = await import("/app.js");
  const id = conversation.add(side, text);
  interpreting.start({id, side, text, ended: "tap"});
  return id;
}, {side, text});
export const stop = (page) => page.evaluate(async () => (await import("/app.js")).interpreting.stop());

/**
 * Answers for the servers. asked lists the questions, spoken the texts, and hold
 * can keep an answer back. seconds is how long each sound is.
 */
export async function serve(page, {seconds = .3, more = () => ({}), hold = () => {}} = {}) {
  const asked = [], spoken = [];
  await page.route("**/api/translate", async (route) => {
    const question = route.request().postDataJSON();
    asked.push(question);
    await hold(question);
    const translation = translations.get(question.text);
    await route.fulfill({json: {outcome: "translated", translation, pieces: [translation], missing_times: [], reasoned: false, ...more(question)}}).catch(() => {});
  });
  await page.route("**/api/speak", (route) => {
    spoken.push(route.request().postDataJSON().text);
    return route.fulfill({contentType: "audio/wav", body: silence(seconds)});
  });
  return {asked, spoken};
}

const settle = (page) => page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));

/** What both halves show for the latest sentence must have its own place. */
export async function checkControls(page) {
  // The words get their size again only after the next frame.
  await settle(page);
  await checkLayout(page);
  const broken = await page.evaluate(() => [...document.querySelectorAll(".words")].flatMap((words) => {
    const all = document.createTreeWalker(words, NodeFilter.SHOW_TEXT), broken = [];
    for (let node = all.nextNode(); node; node = all.nextNode()) for (const word of node.data.matchAll(/[\p{L}\p{M}]+/gu)) {
      const range = document.createRange();
      range.setStart(node, word.index);
      range.setEnd(node, word.index + word[0].length);
      const tops = [...range.getClientRects()].map(({top}) => top);
      if (Math.max(...tops) - Math.min(...tops) > 10) broken.push(word[0].length);
    }
    return broken;
  }));
  assert.deepEqual(broken, [], "a word is broken over two lines");
  const {width, height} = page.viewportSize();
  for (const side of ["top", "bottom"]) {
    const all = {};
    for (const name of ["name", "size", "cross", "talk", "sign", "again", "pencil", "speech", "problem"]) {
      const one = part(page, side, name);
      if (await one.isVisible()) all[name] = await box(one);
    }
    for (const [name, a] of Object.entries(all)) {
      assert.ok(a.left >= 0 && a.top >= 0 && a.right <= width && a.bottom <= height, `${side} ${name} is off the screen`);
      if (["cross", "again", "pencil"].includes(name)) assert.ok(a.right - a.left >= 43.9 && a.bottom - a.top >= 43.9, `${name} is too small to tap`);
      for (const [other, b] of Object.entries(all)) if (name < other) assert.ok(apart(a, b), `${side}: ${name} and ${other} overlap`);
    }
  }
}

const cases = {};

for (const [pairName, pair] of Object.entries(pairs)) {
  for (const [phoneName, viewport] of Object.entries(phones)) {
    cases[`crossing out has its place, ${pairName}, ${phoneName} phone`] = async ({open, shot}) => {
      const page = await open({...viewport, pair});
      const text = said[pair.top].times, back = said[pair.bottom].times;
      await serve(page, {more: () => ({translation: back, pieces: [back], missing_times: ["8:45"]})});
      await page.evaluate(async () => (await import("/app.js")).interpreting.stop());
      // The most there can be: a warning, and a voice that nobody has heard.
      await page.evaluate(() => { HTMLMediaElement.prototype.play = () => Promise.reject(new DOMException("tap first", "NotAllowedError")); });
      await finish(page, "top", text);
      await until(async () => (await states(page, "bottom")).voiceCode === "refused", "the refusal");
      const file = `cross-${pairName}-${phoneName}`;
      await checkControls(page);
      await shot(page, file);
      await cross(page, "bottom").click();
      await checkControls(page);
      await shot(page, `${file}-crossed`);
      await cross(page, "bottom").click();
      await page.locator(".turn").click();
      for (const side of ["top", "bottom"]) for (let i = 0; i < 2; i++) await part(page, side, "size").click();
      await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
      await checkControls(page);
      await shot(page, `${file}-largest-turned`);
    };
  }
}

Object.assign(cases, {
  async "numbers and times are bold on both halves, and the text stays the same"({open, say, shot}) {
    const page = await open();
    await say(page, "top", said.es.times, said.en.times);
    assert.deepEqual(await bold(page, "top"), ["nueve menos cuarto", "14", "1.250,50"]);
    assert.deepEqual(await bold(page, "bottom"), ["8:45", "14", "1,250.50"]);
    assert.deepEqual([await words(page, "top").textContent(), await words(page, "bottom").textContent()], [said.es.times, said.en.times]);
    const weight = (locator) => locator.evaluate((e) => Number(getComputedStyle(e).fontWeight));
    assert.ok(await weight(words(page, "top").locator("b").first()) - await weight(words(page, "top")) >= 300, "it hardly stands out");
    await shot(page, "numbers");
    // Nothing in it becomes part of the page.
    const code = "<img src=x onerror=alert(1)> 5 <b>& 6</b>";
    await say(page, "top", code, code);
    assert.equal(await words(page, "bottom").textContent(), code);
    assert.equal(await words(page, "bottom").locator("img").count(), 0);
    assert.deepEqual(await bold(page, "bottom"), ["1", "5", "6"]);
  },

  async "numbers are found in all 14 languages, and look-alikes are not"({open}) {
    const page = await open();
    const wanted = {
      en: ["At [quarter to nine], take [5]mg at [8:45 p.m.] No one came, I am a fan.", "[one o'clock], [twenty-two], [half past one]"],
      es: ["a las [nueve menos cuarto], una mujer", "a la [una y media], [1.250,50 €]"],
      pt: ["às [oito e meia], uma casa", "[vinte e cinco]"],
      fr: ["à [neuf heures et demie], un téléphone neuf", "[quatre-vingt-dix-neuf], [8h45]"],
      it: ["tu sei gentile, alle [sei]", "all'[una e mezza], [centoventi]"],
      de: ["um [halb neun], ein Mann und eine Frau", "um [8] am Montag, [einundzwanzig Uhr]"],
      cs: ["ve [čtvrt na devět]", "[půl druhé], [pětadvacet]"],
      ru: ["[без четверти девять], один человек", "в [полдевятого], [десять минут девятого]"],
      uk: ["о [восьмій], [за п'ять хвилин дев'ята]", "[пів на дев’яту]"],
      ar: ["[الساعة الثامنة إلا ربعًا] يوم الاثنين", "[الساعة ٨:٤٥]، [خمسة وعشرون]"],
      fa: ["نه، [ساعت نه و نیم]", "[۸:۴۵]، [بیست و پنج]"],
      hi: ["[साढ़े आठ बजे], मुझे दो", "[८:४५], [पैंतालीस]"],
      ko: ["오십시오. [세 시 반], 오후 [8시] [45분]", "만일, 천천히, [다섯 명]"],
      zh: ["我有一点累，[九点差一刻]，十分好", "[8点45分]，[一百二十块]"],
    };
    const found = await page.evaluate(async (wanted) => {
      const {numbersIn} = await import("/numbers.js");
      return Object.fromEntries(Object.entries(wanted).map(([language, texts]) => [language, texts.map((text) =>
        numbersIn(text.replace(/[[\]]/g, ""), language).map(({text, number}) => (number ? `[${text}]` : text)).join(""))]));
    }, wanted);
    assert.deepEqual(found, wanted);
    const slow = await page.evaluate(async () => {
      const {numbersIn} = await import("/numbers.js");
      const from = performance.now();
      for (const language of ["en", "de", "it", "ar", "ko", "zh"]) for (const text of ["one ".repeat(1000), "to ".repeat(1300), "einund".repeat(660), "십".repeat(4000), "一".repeat(4000), "1.".repeat(2000)]) numbersIn(text, language);
      return performance.now() - from;
    });
    assert.ok(slow < 1500, `${slow} ms`);
  },

  async "either person crosses the sentence out, the voice stops, and a tap takes it back"({open}) {
    const page = await open({...small});
    const {asked, spoken} = await serve(page, {seconds: 5});
    await finish(page, "top", said.es.short);
    for (const side of ["top", "bottom"]) {
      if (side === "bottom") await again(page, "bottom").click();
      await until(async () => (await states(page, "bottom")).state === "speaking", "the voice");
      await until(() => spoken.length > 0, "the sound");
      assert.equal(await cross(page, side).getAttribute("aria-label"), "Cross it out");
      await cross(page, side).click();
      assert.deepEqual([await crossed(page, "top"), await crossed(page, "bottom")], [[said.es.short], [said.en.short]]);
      const {line, dim} = await words(page, "bottom").locator(".sentence").evaluate((e) => ({line: getComputedStyle(e).textDecorationLine, dim: Number(getComputedStyle(e).opacity)}));
      assert.ok(line.includes("line-through") && dim < .8);
      assert.deepEqual([(await states(page, "bottom")).state, (await states(page, "bottom")).voice], ["idle", null]);
      assert.equal(await again(page, "bottom").isVisible(), false);
      assert.deepEqual(await part(page, "bottom", "unseen").allTextContents(), ["Crossed out"]);
      assert.deepEqual([await cross(page, "top").getAttribute("aria-label"), await cross(page, "bottom").getAttribute("aria-label")], ["Undo", "Undo"]);
      await cross(page, side).click();
      assert.deepEqual([await crossed(page, "top"), await crossed(page, "bottom")], [[], []]);
      assert.deepEqual(await part(page, "bottom", "unseen").allTextContents(), [""]);
      // It can be heard again, but does not start by itself.
      assert.equal((await states(page, "bottom")).voice, "wanted");
    }
    assert.equal(asked.length, 1, "it was translated again");
    // Saying it again: the crossed-out one does not go along.
    await cross(page, "top").click();
    await finish(page, "top", said.es.more);
    await until(async () => await words(page, "bottom").textContent() === said.en.more, "the new one");
    assert.deepEqual(asked[1].earlier, []);
    assert.deepEqual([await crossed(page, "top"), await crossed(page, "bottom")], [[], []]);
  },

  async "a sentence crossed out before its translation, and taken back"({open}) {
    const page = await open({...small});
    let answer;
    const {asked, spoken} = await serve(page, {hold: () => new Promise((done) => { answer = done; })});
    await finish(page, "top", said.es.short);
    await until(() => answer, "the question");
    await cross(page, "bottom").click();
    assert.equal(await words(page, "bottom").textContent(), "Tap and speak");
    assert.equal(await part(page, "bottom", "note").isVisible(), false);
    assert.deepEqual(await crossed(page, "top"), [said.es.short]);
    answer();
    await page.waitForTimeout(150);
    assert.equal(await words(page, "bottom").textContent(), "Tap and speak", "it came after all");
    assert.deepEqual(spoken, []);
    answer = undefined;
    await cross(page, "bottom").click();
    await until(() => answer, "the second question");
    assert.equal(await part(page, "bottom", "note").isVisible(), true);
    answer();
    await until(async () => await words(page, "bottom").textContent() === said.en.short, "the translation");
    await until(() => spoken.length === 1, "the voice");
    assert.equal(asked.length, 2);
  },

  async "two sentences in a row are both shown, and spoken in order"({open, shot}) {
    const page = await open({...small});
    const answers = {};
    const {spoken} = await serve(page, {hold: ({text}) => new Promise((done) => { answers[text] = done; })});
    const both = [said.en.short, said.en.more];
    const lines = () => words(page, "bottom").locator(".sentence").allTextContents();
    await finish(page, "top", said.es.short);
    await until(() => answers[said.es.short], "the first question");
    await stop(page); // as the talk button does
    await finish(page, "top", said.es.more);
    await until(() => answers[said.es.more], "the second question");
    answers[said.es.short]();
    await until(async () => (await lines()).length === 1, "the first translation");
    assert.equal(await part(page, "bottom", "note").isVisible(), true);
    assert.ok(apart(await box(words(page, "bottom")), await box(part(page, "bottom", "note"))), "the dots are over the words");
    await shot(page, "two-waiting");
    assert.deepEqual(spoken, []);
    answers[said.es.more]();
    await until(() => spoken.length === 2, "both sounds");
    await until(async () => (await states(page, "bottom")).state === "idle", "the end");
    assert.deepEqual(spoken, both);
    assert.deepEqual(await lines(), both);
    assert.equal(await words(page, "top").textContent(), said.es.more);
    await shot(page, "two-sentences");
    // Both were heard, so the next one is alone.
    const third = finish(page, "top", said.es.long);
    await until(() => answers[said.es.long], "the third question");
    answers[said.es.long]();
    await third;
    await until(() => spoken.length === 3, "the third sound");
    assert.deepEqual(await lines(), [said.en.long]);
  },

  async "an earlier sentence that can't be translated is not lost: a message, and one tap tries it again"({open, allow, shot}) {
    allow(/status of 502/);
    for (const [name, first, second, back] of [["es-en", said.es.short, said.es.more, said.en.more],
      ["ar-en", said.ar.short, said.ar.times, said.en.times], ["en-ar", said.en.answer, said.en.times, said.ar.times]]) {
      const [pair, line] = [pairs[name], "bottom"];
      const page = await open({...small, pair});
      let works = false;
      const {asked, spoken} = await serve(page, {seconds: .2, more: ({text}) => (text === second ? {translation: back, pieces: [back], missing_times: ["8:45"]} : {})});
      await page.route("**/api/translate", (route) => (!works && route.request().postDataJSON().text === first
        ? route.fulfill({status: 502, json: {error: {code: "wrong_language"}}}) : route.fallback()));
      const problem = (side) => part(page, side, "problem");
      const lines = () => words(page, line).locator(".sentence").allTextContents();
      await finish(page, "top", first);
      await stop(page); // they go on
      await finish(page, "top", second);
      await until(() => spoken.length === 1, "the voice of the second");
      await until(async () => (await states(page, line)).voice === "ready" && (await states(page, line)).state === "failed", "the failure");
      assert.deepEqual(await lines(), [first, back], "the original of the first, and the second");
      assert.deepEqual(await words(page, "top").locator("[data-failed]").allTextContents(), [first], "the speaker can't see which one");
      assert.equal(await problem("bottom").getAttribute("data-message"), "notTranslated");
      assert.equal(await problem("top").getAttribute("data-message"), "sayOtherwise");
      // All that there can be at once: hear the second again, so that the snail comes too.
      await until(async () => !(await again(page, "bottom").getAttribute("data-speaking") === ""), "the end");
      await page.waitForTimeout(500);
      await again(page, "bottom").click();
      await until(async () => await again(page, "bottom").getAttribute("data-slow") === "", "the snail");
      await page.waitForTimeout(500);
      await settle(page);
      await shot(page, `crowded-${name}`);
      await page.locator(".turn").click();
      for (const side of ["top", "bottom"]) for (let i = 0; i < 2; i++) await part(page, side, "size").click();
      await settle(page);
      await shot(page, `crowded-${name}-largest-turned`);
      await checkControls(page);
      await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
      await settle(page);
      await shot(page, `crowded-${name}-largest-twice-turned`);
      await checkControls(page);
      for (const side of ["top", "bottom"]) {
        const [outer, latest] = [await box(part(page, side, "speech")), await box(words(page, side).locator(".sentence").last())];
        const inSight = Math.min(outer.bottom, latest.bottom) - Math.max(outer.top, latest.top);
        assert.ok(inSight >= .8 * (outer.bottom - outer.top) || inSight >= latest.bottom - latest.top - 1, `${side}: the latest sentence gives way to the old one`);
      }
      works = true;
      await problem("bottom").getByRole("button").click();
      await until(() => spoken.length === 2, "the voice of the first");
      assert.deepEqual(await lines(), [translations.get(first), back]);
      assert.equal(await problem("bottom").isVisible(), false);
      assert.equal(asked.filter(({text}) => text === second).length, 1, "the second was asked for again");
    }
  },

  async "without a voice, two quick sentences are both shown, but not one that had time to be read"({open}) {
    const page = await open({...small, prepare: (page) => page.route("**/api/languages", (route) => route.fulfill({
      json: {languages: [{code: "en", voices: []}, {code: "es", voices: ["female"]}], voices_known: true},
    }))});
    await page.waitForLoadState("networkidle");
    const {spoken} = await serve(page);
    const lines = () => words(page, "bottom").locator(".sentence").allTextContents();
    const shows = (wanted) => until(async () => JSON.stringify(await lines()) === JSON.stringify(wanted), wanted.length);
    await finish(page, "top", said.es.short);
    await shows([said.en.short]);
    await finish(page, "top", said.es.more);
    await shows([said.en.short, said.en.more]);
    await page.waitForTimeout(5100);
    await finish(page, "top", said.es.misheard);
    await shows([said.en.misheard]);
    assert.deepEqual(spoken, []);
  },

  async "a voice that was cut off goes on with the next sentence, and before an answer"({open}) {
    const page = await open({...small});
    const {spoken} = await serve(page, {seconds: 4});
    await finish(page, "top", said.es.short);
    await until(async () => (await states(page, "bottom")).state === "speaking" && spoken.length === 1, "the voice");
    await stop(page);
    await finish(page, "top", said.es.more);
    await until(() => spoken.at(-1) === said.en.more, "the second sound");
    assert.deepEqual(await words(page, "bottom").locator(".sentence").allTextContents(), [said.en.short, said.en.more]);
    // Crossing out takes only the last one.
    await cross(page, "bottom").click();
    assert.deepEqual(await crossed(page, "bottom"), [said.en.more]);
    assert.equal((await states(page, "bottom")).voice, "wanted");
    await stop(page);
    await finish(page, "bottom", said.en.answer);
    // More in missed.mjs. What was crossed out does not come back.
    assert.deepEqual(await words(page, "bottom").locator(".sentence").allTextContents(), [said.en.short, said.en.answer]);
    await until(() => spoken.length >= 2 && spoken.at(-1) !== said.en.more, "the voice of the first");
  },
});

cases["nothing can be crossed out while somebody speaks"] = async ({open, servers}) => {
  servers.hears = {text: said.es.short, language: "es"};
  const page = await open({hears: [.3, "speech", 20]});
  await page.locator(".talk").first().click();
  await until(async () => await words(page, "top").textContent() === said.es.short, "the words");
  for (const side of ["top", "bottom"]) for (const control of [cross]) assert.equal(await control(page, side).isVisible(), false);
  await page.locator(".talk").first().click();
  await until(async () => await cross(page, "bottom").isVisible(), "the cross");
};
cases["nothing can be crossed out while somebody speaks"].microphone = true;

export default cases;

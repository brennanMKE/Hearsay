// The screen itself (0015). Each case is a name and a function; run.mjs says
// what a case gets and what is checked after every one.

import assert from "node:assert/strict";
import {prompt} from "../prompt.mjs";
import {said} from "../said.mjs";
import {stored} from "../stored.mjs";

const small = {width: 320, height: 568};
const phones = {small, usual: {width: 390, height: 844}, sideways: {width: 844, height: 390}};
const pairs = {"es-en": {top: "es", bottom: "en"}, "ar-en": {top: "ar", bottom: "en"}};

/** Fails if anything is cut off, overlaps or makes the page scroll. */
export async function checkLayout(page) {
  const found = await page.evaluate(() => {
    const box = (e) => { const {left, top, right, bottom} = e.getBoundingClientRect(); return {left, top, right, bottom}; };
    const all = {};
    for (const half of document.querySelectorAll(".half")) {
      for (const part of ["talk", "name", "size", "speech"]) all[`${half.dataset.side} ${part}`] = box(half.querySelector(`.${part}`));
    }
    all.turn = box(document.querySelector(".turn"));
    all.globe = box(document.querySelector(".globe"));
    const about = document.querySelector(".about");
    if (!about.hidden) all.about = box(about);
    const clear = document.querySelector(".clear");
    if (!clear.hidden) all.clear = box(clear);
    const root = document.scrollingElement;
    return {
      all, width: innerWidth, height: innerHeight,
      scrolls: root.scrollHeight > innerHeight || root.scrollWidth > innerWidth,
      cut: [...document.querySelectorAll(".name, .size, .talk, .clear, .speech")].filter((e) => e.scrollWidth > e.clientWidth).map((e) => e.className),
      halves: [...document.querySelectorAll(".half")].map((half) => half.offsetHeight * half.offsetWidth),
    };
  });
  assert.equal(found.scrolls, false, "the page scrolls");
  assert.deepEqual(found.cut, [], "something is wider than its place");
  assert.ok(Math.abs(found.halves[0] / found.halves[1] - 1) < .02, "the halves differ in size");
  const parts = Object.entries(found.all);
  for (const [name, a] of parts) {
    assert.ok(a.left >= 0 && a.top >= 0 && a.right <= found.width && a.bottom <= found.height, `${name} is off the screen`);
    if (/talk|size|turn|clear|globe|about/.test(name)) assert.ok(a.right - a.left >= 44 && a.bottom - a.top >= 44, `${name} is too small to tap`);
    for (const [other, b] of parts) {
      if (name < other) assert.ok(a.right <= b.left + .5 || b.right <= a.left + .5 || a.bottom <= b.top + .5 || b.bottom <= a.top + .5, `${name} and ${other} overlap`);
    }
  }
}

const speech = (page, side) => page.locator(`.half[data-side=${side}] .speech`);
const words = (page, side) => page.locator(`.half[data-side=${side}] .words`);
const size = (page, side) => words(page, side).evaluate((e) => parseFloat(getComputedStyle(e).fontSize));
const scrolls = (page, side) => speech(page, side).evaluate((e) => e.scrollHeight > e.clientHeight);

const cases = {};

for (const [pairName, pair] of Object.entries(pairs)) {
  for (const [phoneName, viewport] of Object.entries(phones)) {
    cases[`layout, ${pairName}, ${phoneName} phone`] = async ({open, say, shot}) => {
      const page = await open({...viewport, pair});
      const file = `${pairName}-${phoneName}`;
      await checkLayout(page);
      await shot(page, `${file}-empty`);
      await say(page, "top", said[pair.top].short, said.en.short);
      await checkLayout(page);
      await shot(page, `${file}-short`);
      assert.ok(await size(page, "bottom") >= 32, "a short sentence is not large");
      await say(page, "top", said[pair.top].long, said.en.long);
      await checkLayout(page);
      await shot(page, `${file}-long`);
    };
  }
}

Object.assign(cases, {
  async "dark, and larger text"({open, say, shot}) {
    const page = await open({...small, colorScheme: "dark", reducedMotion: "reduce", pair: pairs["ar-en"]});
    await say(page, "bottom", said.en.answer, said.ar.answer);
    await shot(page, "dark");
    const before = await size(page, "bottom");
    // As a phone set to text twice as large. Tests may change styles; the page may not have them inline.
    await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
    await say(page, "bottom", said.en.long, said.ar.long);
    await checkLayout(page);
    assert.ok(await size(page, "bottom") > 32, "the smallest size does not follow the phone's text size");
    assert.ok(before > 24);
    assert.ok((await speech(page, "bottom").boundingBox()).height >= 120, "large text leaves no room for the sentence");
    assert.equal(await page.locator(".name button").last().evaluate((e) => {
      const range = document.createRange();
      range.selectNodeContents(e.querySelector(".own"));
      return range.getClientRects().length;
    }), 1, "the language's name is broken over two lines");
    await shot(page, "larger-text");
    assert.equal(await page.locator(".talk").first().evaluate((e) => getComputedStyle(e).transitionDuration), "0s");
  },

  async "long text shrinks to a readable size, then scrolls"({open, say}) {
    const page = await open({...small});
    await say(page, "top", said.es.short, said.en.short);
    const large = await size(page, "bottom");
    assert.equal(await scrolls(page, "bottom"), false);
    await say(page, "bottom", said.en.answer, said.es.short);
    const middle = await size(page, "bottom");
    assert.equal(await scrolls(page, "bottom"), false);
    await say(page, "top", said.es.long, said.en.long);
    assert.ok(large > middle && middle > 24, `${large}, ${middle}`);
    assert.equal(await size(page, "bottom"), 24);
    assert.equal(await scrolls(page, "bottom"), true);
    // There is more below, and the end can be reached, with a keyboard too.
    const box = speech(page, "bottom");
    assert.equal(await box.getAttribute("data-below"), "");
    assert.equal(await box.getAttribute("tabindex"), "0");
    await box.evaluate((e) => { e.scrollTop = e.scrollHeight; });
    await page.waitForFunction(() => {
      const e = document.querySelector(".half[data-side=bottom] .speech");
      return e.hasAttribute("data-above") && !e.hasAttribute("data-below");
    });
    // The next sentence starts at its beginning.
    await say(page, "top", said.es.long, `${said.en.long} ${said.en.answer}`);
    assert.equal(await box.evaluate((e) => e.scrollTop), 0);
  },

  async "a long word stays whole"({open, say, shot}) {
    const page = await open({...small});
    await say(page, "bottom", said.en.longWord, said.es.short);
    await checkLayout(page);
    await shot(page, "long-word");
    assert.ok(await size(page, "bottom") >= 24);
  },

  async "the words have their language and direction, and the rest the main one"({open, say}) {
    const page = await open({pair: pairs["ar-en"]});
    await say(page, "bottom", said.en.answer, said.ar.answer);
    const top = page.locator(".half[data-side=top]"), bottom = page.locator(".half[data-side=bottom]");
    assert.deepEqual([await words(page, "top").getAttribute("lang"), await words(page, "top").getAttribute("dir")], ["ar", "rtl"]);
    assert.deepEqual([await top.getAttribute("lang"), await top.getAttribute("dir")], ["en", "ltr"]);
    assert.deepEqual([await bottom.getAttribute("lang"), await bottom.getAttribute("dir")], ["en", "ltr"]);
    assert.equal(await top.locator(".name").textContent(), "العربية Arabic");
    assert.equal(await words(page, "top").textContent(), said.ar.answer);
    assert.equal(await words(page, "bottom").textContent(), said.en.answer);
    // Buttons are where the reader of the main language looks for them.
    const middle = 390 / 2;
    assert.ok((await top.locator(".name").boundingBox()).x < middle);
    assert.ok((await bottom.locator(".name").boundingBox()).x < middle);
    await page.evaluate(async () => (await import("/app.js")).conversation.setMain("ar"));
    assert.ok((await bottom.locator(".name").boundingBox()).x > middle);
    assert.equal(await page.getByRole("button", {name: "تكلّم", exact: true}).count(), 2);
  },

  async "clear empties the screen"({open, say, shot}) {
    const page = await open();
    const clear = page.locator(".clear");
    assert.equal(await clear.isVisible(), false);
    const id = await say(page, "top", said.es.short, said.en.short);
    await clear.click();
    await checkEmpty(page);
    assert.equal(await clear.isVisible(), false);
    // An answer that comes late does not bring it back.
    const late = await page.evaluate(async ([id, translation]) => (await import("/app.js")).conversation.update(id, {translation}), [id, said.en.short]);
    assert.equal(late, false);
    await checkEmpty(page);
  },

  async "closing the page ends the work and empties it"({open, say}) {
    const page = await open();
    await say(page, "top", said.es.short, said.en.short);
    const aborted = await page.evaluate(async () => {
      const {signal} = (await import("/app.js")).conversation;
      dispatchEvent(new PageTransitionEvent("pagehide", {persisted: true}));
      return signal.aborted;
    });
    assert.equal(aborted, true);
    await checkEmpty(page);
  },

  async "10 minutes without use empties the screen"({open, say}) {
    const page = await open({clock: true});
    await say(page, "top", said.es.short, said.en.short);
    await page.clock.runFor("09:50");
    assert.equal(await words(page, "bottom").textContent(), said.en.short);
    await page.locator(".words").first().click(); // any touch is use
    await page.clock.runFor("09:50");
    assert.equal(await words(page, "bottom").textContent(), said.en.short);
    await page.clock.runFor("00:11");
    await checkEmpty(page);
  },

  async "a phone that slept for 10 minutes shows nothing old"({open, say}) {
    for (const back of ["visibilitychange", "a tap"]) {
      const page = await open({clock: true});
      await page.clock.pauseAt(Date.now() + 60_000);
      await say(page, "top", said.es.short, said.en.short);
      // The time moves on, but no timer runs.
      await page.clock.setSystemTime(Date.now() + 60_000 + 10 * 60_000);
      assert.equal(await words(page, "bottom").textContent(), said.en.short);
      if (back === "a tap") await page.locator(".words").first().click();
      else await page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
      await checkEmpty(page);
    }
  },

  async "only the pair and the accepted notice are stored"({open, say}) {
    const page = await open();
    await say(page, "top", said.es.long, said.en.long);
    await say(page, "bottom", said.en.answer, said.es.short);
    await page.locator(".talk").first().click();
    await page.locator(".clear").click();
    assert.deepEqual(await stored(page), {local: {"hearsay.languages": "es-en", "hearsay.notice": "hosted"}, session: {}, cookies: "", databases: [], caches: []});
  },

  async "every language has every message"({open}) {
    const page = await open();
    const missing = await page.evaluate(async () => {
      const {languages, messages, say, direction} = await import("/strings.js");
      return languages.flatMap((language) => messages.filter((message) => {
        try { return !say(language, message) || !/^(ltr|rtl)$/.test(direction(language)); } catch { return true; }
      }).map((message) => `${language} ${message}`));
    });
    assert.deepEqual(missing, []);
  },
});

async function checkEmpty(page) {
  const text = await page.locator("body").innerText();
  for (const sentence of [said.es.short, said.en.short]) assert.ok(!text.includes(sentence), "it still shows what was said");
  assert.equal(await words(page, "top").textContent(), prompt("es"));
  assert.equal(await words(page, "bottom").textContent(), "Tap and speak");
  assert.equal(await page.evaluate(async () => (await import("/app.js")).conversation.turns.length), 0);
}

export default cases;

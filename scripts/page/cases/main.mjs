// The main language of all buttons and messages (0041).

import assert from "node:assert/strict";
import {direction, languages, say as text} from "../../../web/strings.js";
import {said} from "../said.mjs";
import {stored} from "../stored.mjs";
import {finish, small, until, words} from "./mistakes.mjs";
import {checkLayout} from "./screen.mjs";

const usual = {width: 390, height: 844}, wide = {width: 1288, height: 709};
const pair = {top: "en", bottom: "ko"};
const calmly = (page) => page.waitForTimeout(450); // as in choose.mjs
const globe = (page) => page.locator(".globe");
const option = (page, code) => page.locator(".main-language li button", {has: page.locator(`.own[lang=${code}]`)});
const down = (page) => page.route("**/api/translate", (route) => route.fulfill({status: 503, json: {error: {code: "down"}}}));

async function choose(page, code) {
  await globe(page).click();
  await calmly(page);
  await option(page, code).click();
}

/** Every button, link and message in sight, without languages' names in their own writing. */
const controls = (page) => page.evaluate(() => {
  const found = [];
  for (const el of document.querySelectorAll("button, a, [role=img], .problem, .spoken, .unseen")) {
    if (!el.checkVisibility({visibilityProperty: true})) continue;
    const copy = el.cloneNode(true);
    for (const own of copy.querySelectorAll(".own")) own.remove();
    found.push(copy.textContent, el.title, el.ariaLabel ?? "");
  }
  return found.map((one) => one.trim()).filter(Boolean);
});

async function failedTranslation(page) {
  await finish(page, "top", said.en.short);
  await page.locator(".half[data-side=bottom] .problem .pill").waitFor();
}

const cases = {};

for (const [name, viewport] of Object.entries({small, usual, wide})) {
  cases[`main language: a failure is in English beside Korean, and the other way, ${name} window`] = async ({open, allow, shot}) => {
    allow(/status of 503/);
    const page = await open({...viewport, pair, prepare: down});
    await failedTranslation(page);
    let found = await controls(page);
    assert.ok(found.includes(text("en", "clear")) && found.some((one) => one.includes(text("en", "noTranslating"))), found.join("|"));
    assert.deepEqual(found.filter((one) => /\p{Script=Hangul}/u.test(one)), [], "Korean, though English is the main language");
    assert.equal(await page.locator(".half[data-side=bottom] .name").innerText().then((name) => name.replace(/\s+/g, " ").trim()), "한국어 Korean");
    await checkLayout(page);
    await shot(page, `main-${name}-en`);

    await choose(page, "ko");
    found = await controls(page);
    assert.ok(found.some((one) => one.includes(text("ko", "noTranslating"))), found.join("|"));
    // The language that Korean readers know as 영어, and the size's numbers, are the exception.
    assert.deepEqual(found.filter((one) => !/\p{Script=Hangul}/u.test(one)), [], "not Korean, though it is the main language");
    assert.deepEqual([await words(page, "top").textContent(), await words(page, "bottom").textContent()], [said.en.short, said.en.short], "the conversation is gone");
    await checkLayout(page);
    await shot(page, `main-${name}-ko`);

    await page.locator(".turn").click();
    await choose(page, "ar");
    assert.equal(await page.locator(".half[data-side=top]").getAttribute("dir"), "rtl");
    await checkLayout(page);
    await shot(page, `main-${name}-ar-turned`);
  };
}

Object.assign(cases, {
  async "main language: the invitation is in the person's language, and below it in the main one"({open, shot}) {
    for (const viewport of [small, usual, wide]) {
      const page = await open({...viewport, pair});
      assert.equal(await words(page, "top").innerText(), text("en", "prompt"));
      assert.deepEqual((await words(page, "bottom").innerText()).split(/\n+/), [text("ko", "prompt"), text("en", "prompt")]);
      assert.equal(await words(page, "bottom").getAttribute("lang"), "ko");
      assert.equal(await words(page, "bottom").locator("small").getAttribute("lang"), "en");
      await checkLayout(page);
      await shot(page, `main-invitation-${viewport.width}`);
    }
  },

  async "main language: it is the phone's, until somebody chooses another, which is remembered"({open}) {
    const page = await open({pair, locale: "ko-KR"});
    const now = () => page.evaluate(async () => (await import("/app.js")).conversation.main);
    assert.equal(await now(), "ko");
    assert.equal((await stored(page)).local["hearsay.main"], undefined);
    await choose(page, "de");
    assert.equal((await stored(page)).local["hearsay.main"], "de");
    await page.reload();
    assert.equal(await now(), "de");
    assert.deepEqual(await page.evaluate(async () => (await import("/app.js")).conversation.languages), pair);
    assert.equal(await page.evaluate(() => document.documentElement.lang), "de");
    const swedish = await open({pair, locale: "sv-SE"});
    assert.equal(await swedish.evaluate(async () => (await import("/app.js")).conversation.main), "en");
  },

  async "main language: the list has every language, fits, and works with a keyboard"({open, shot}) {
    for (const viewport of [small, usual, wide, {width: 568, height: 320}]) {
      const page = await open({...viewport, pair});
      await globe(page).focus();
      await page.keyboard.press("Enter");
      const list = page.locator(".main-language");
      assert.equal(await list.locator("li").count(), languages.length);
      assert.equal(await list.locator("[aria-current] .own").textContent(), "English");
      const cut = await list.evaluate((list) => [...list.querySelectorAll("button, h2")].filter((e) => {
        const {left, right, height} = e.getBoundingClientRect();
        return e.scrollWidth > e.clientWidth || left < 0 || right > innerWidth || (e.matches("button") && height < 44);
      }).map((e) => e.textContent));
      assert.deepEqual(cut, []);
      await shot(page, `main-list-${viewport.width}`);
      await page.keyboard.press("Escape");
      assert.equal(await list.isVisible(), false);
      assert.equal(await page.evaluate(() => document.activeElement.className), "globe");
      await page.keyboard.press("Enter");
      await option(page, "ko").focus();
      await page.keyboard.press("Enter");
      await until(async () => await list.locator("h2").isVisible() === false, "the list to close");
      assert.equal(await page.locator(".turn").getAttribute("aria-label"), text("ko", "turn"));
    }
  },

  async "main language: it can be changed before both people have a language"({open, shot}) {
    for (const [locale, side] of [["en-US", "top"], ["sv-SE", "bottom"]]) {
      const page = await open({...small, pair: null, locale});
      const button = page.locator(`.choice[data-side=${side}] .choice-bar button`).first();
      await button.waitFor();
      await shot(page, `main-first-${side}`);
      await page.waitForTimeout(450); // a double tap is ignored
      assert.equal(await button.getAttribute("aria-label"), `${text("en", "main")}: ${text("en", "name")}`);
      const {width, height} = await button.boundingBox();
      assert.ok(width >= 44 && height >= 44);
      await button.click();
      await page.waitForTimeout(450);
      await option(page, "ko").click();
      assert.equal(await page.locator(".main-language").isVisible(), false);
      assert.equal(await page.locator(`.choice[data-side=${side}]`).getAttribute("aria-label"), text("ko", "choose"));
      assert.equal(await page.evaluate(() => localStorage.getItem("hearsay.main")), "ko");
    }
  },

  async "main language: every button that is only a symbol says what it does"({open, say}) {
    const page = await open({pair});
    await say(page, "bottom", said.en.short, said.en.short);
    const unnamed = await page.evaluate(() => [...document.querySelectorAll("button")]
      .filter((b) => b.checkVisibility({visibilityProperty: true}) && !b.innerText.trim() && !(b.title && b.title === b.ariaLabel)).map((b) => b.className));
    assert.deepEqual(unnamed, []);
  },

  async "main language: the notice is in both people's languages, and its button in the main one"({open, shot}) {
    const page = await open({pair: {top: "es", bottom: "ko"}, notice: true});
    const lang = (side) => page.locator(`.notice section[data-side=${side}]`).getAttribute("lang");
    assert.equal(await page.locator(".accept").innerText(), text("en", "understood"));
    // English is on neither half, so its reader has the bottom one.
    assert.deepEqual([await lang("top"), await lang("bottom")], ["es", "en"]);
    await shot(page, "main-notice");
    const other = await open({pair, notice: true});
    assert.equal(await other.locator(".notice section[data-side=bottom]").getAttribute("lang"), "ko");
  },

  async "main language: text goes the right way in every one of them"({open}) {
    const page = await open({...small, pair});
    for (const code of languages) {
      await page.evaluate(async (code) => (await import("/app.js")).conversation.setMain(code), code);
      assert.equal(await page.locator(".half[data-side=top]").getAttribute("dir"), direction(code));
      await checkLayout(page);
    }
  },
});

export default cases;

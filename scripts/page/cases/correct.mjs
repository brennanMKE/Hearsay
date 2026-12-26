// Correcting by typing what was heard (0029).

import assert from "node:assert/strict";
import {said} from "../said.mjs";
import {apart, box, cross, crossed, finish, pairs, part, serve, small, states, until, words} from "./mistakes.mjs";

const pencil = (page, side) => part(page, side, "pencil");
const sheet = (page) => page.locator(".correct");
const field = (page) => page.locator(".correct-words");
const calmly = (page) => page.waitForTimeout(450); // taps right after it opens don't count
const turns = (page) => page.evaluate(async () => (await import("/app.js")).conversation.turns);

const cases = {
  async "a tap on the heard words opens them for typing, and the new text is translated"({open, shot}) {
    for (const way of ["words", "pencil"]) {
      const page = await open({...small});
      const {asked, spoken} = await serve(page, {seconds: 2});
      await finish(page, "top", said.es.misheard);
      await until(async () => (await states(page, "bottom")).state === "speaking" && spoken.length === 1, "the voice");
      assert.equal(await pencil(page, "bottom").isVisible(), false, "the listener can't correct it");
      await words(page, "bottom").click();
      assert.equal(await sheet(page).isVisible(), false);
      assert.equal(await pencil(page, "top").getAttribute("aria-label"), "Correct the words");
      await (way === "words" ? words : pencil)(page, "top").click();
      assert.equal((await states(page, "bottom")).state, "idle", "the voice goes on");
      assert.equal(await field(page).inputValue(), said.es.misheard);
      assert.equal(await field(page).evaluate((e) => e === document.activeElement), true);
      assert.deepEqual(await sheet(page).evaluate((e) => [e.lang, e.dir, e.dataset.side]), ["en", "ltr", "top"]);
      assert.deepEqual(await field(page).evaluate((e) => [e.lang, e.dir]), ["es", "ltr"]);
      assert.deepEqual(await field(page).evaluate((e) => [e.spellcheck, e.maxLength, ...["autocomplete", "autocorrect", "writingsuggestions", "data-gramm"].map((name) => e.getAttribute(name))]),
        [false, 4000, "off", "off", "false", "false"]);
      await shot(page, `correct-${way}`);
      await field(page).fill(`  ${said.es.short}\n`);
      await calmly(page);
      await page.getByRole("button", {name: "Done"}).click();
      assert.equal(await sheet(page).isVisible(), false);
      assert.equal(await words(page, "top").textContent(), said.es.short);
      assert.deepEqual(await crossed(page, "bottom"), [said.en.misheard]);
      await until(() => spoken.at(-1) === said.en.short, "the new voice");
      assert.deepEqual(await words(page, "bottom").locator(".sentence").allTextContents(), [said.en.misheard, said.en.short]);
      assert.deepEqual(await crossed(page, "bottom"), [said.en.misheard], "the new one is crossed out");
      assert.equal(await words(page, "bottom").locator("[aria-hidden]").count(), 1);
      await shot(page, `corrected-${way}`);
      assert.deepEqual(spoken, [said.en.misheard, said.en.short]);
      assert.deepEqual(asked[1], {text: said.es.short, from: "es", to: "en", earlier: []});
      assert.equal(await field(page).inputValue(), "", "it keeps the words");
    }
  },

  async "nothing typed, the same text or cancel change nothing"({open}) {
    const page = await open({...small});
    const {asked} = await serve(page);
    await finish(page, "bottom", said.en.answer);
    await until(async () => await words(page, "top").textContent() !== "" && asked.length === 1, "the translation");
    const before = await turns(page);
    const ways = {
      nothing: async () => { await field(page).fill(" \n "); await page.getByRole("button", {name: "Done"}).click(); },
      "the same": async () => { await field(page).fill(` ${said.en.answer} `); await field(page).press("Enter"); },
      cancel: async () => { await field(page).fill("Something else."); await page.getByRole("button", {name: "Cancel"}).click(); },
      escape: async () => { await field(page).fill("Something else."); await page.keyboard.press("Escape"); },
    };
    for (const [name, way] of Object.entries(ways)) {
      await pencil(page, "bottom").focus();
      await page.keyboard.press("Enter");
      assert.equal(await sheet(page).isVisible(), true, name);
      await calmly(page);
      await way();
      await until(async () => !await sheet(page).isVisible(), `${name} to close it`);
      assert.deepEqual(await turns(page), before, name);
      assert.equal(await pencil(page, "bottom").evaluate((e) => e === document.activeElement), true, `${name}: a keyboard lost its place`);
    }
    assert.equal(asked.length, 1);
  },

  async "the sheet fits above a phone's keyboard, upright, in both directions"({open, say, shot}) {
    for (const [side, language, room] of [["top", "ar", {width: 320, height: 240}], ["bottom", "en", {width: 320, height: 240}], ["top", "ar", {width: 568, height: 140}]]) {
      const page = await open({...small, pair: pairs["ar-en"]});
      await page.locator(".turn").click();
      for (let i = 0; i < 2; i++) await part(page, side, "size").click();
      await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
      await say(page, side, said[language].long, said[language === "en" ? "ar" : "en"].long);
      await pencil(page, side).click();
      // A keyboard makes only the visual viewport smaller. The test makes the numbers up.
      await page.setViewportSize({width: room.width, height: 568});
      await page.evaluate(({height}) => {
        for (const [name, value] of Object.entries({height, offsetTop: 30, scale: 1})) Object.defineProperty(visualViewport, name, {value, configurable: true});
        visualViewport.dispatchEvent(new Event("resize"));
      }, room);
      const all = Object.fromEntries(await Promise.all([".correct", ".correct-words", ".correct-cancel", ".correct-done"].map(async (name) => [name, await box(page.locator(name))])));
      assert.deepEqual([all[".correct"].top, all[".correct"].bottom], [30, 30 + room.height]);
      for (const [name, {left, top, right, bottom}] of Object.entries(all)) assert.ok(left >= 0 && right <= room.width && top >= 30 && bottom <= 30 + room.height, `${name} is out of sight`);
      assert.ok(all[".correct-words"].bottom - all[".correct-words"].top >= 100, "no room to type");
      assert.ok(apart(all[".correct-cancel"], all[".correct-done"]));
      assert.deepEqual(await page.locator(".correct-bar button").evaluateAll((all) => all.filter((e) => e.scrollWidth > e.clientWidth).length), 0, "a word is cut off");
      // Not upside down, also for the turned half: the keyboard is upright too.
      assert.equal(await sheet(page).evaluate((e) => getComputedStyle(e).transform), "none");
      assert.equal(await sheet(page).evaluate((e) => e.dir), "ltr");
      assert.equal(await field(page).evaluate((e) => e.dir), language === "ar" ? "rtl" : "ltr");
      await shot(page, `correct-keyboard-${side}-${room.height}`);
    }
  },

  async "emptying the conversation closes the sheet, and typing counts as use"({open, say}) {
    const page = await open({clock: true});
    await say(page, "top", said.es.misheard, said.en.misheard);
    await pencil(page, "top").click();
    await page.clock.runFor("09:50");
    await field(page).evaluate((e) => e.dispatchEvent(new InputEvent("input", {bubbles: true}))); // such as from dictation
    await page.clock.runFor("09:50");
    assert.equal(await sheet(page).isVisible(), true);
    await page.clock.runFor("00:11");
    assert.equal(await sheet(page).isVisible(), false);
    assert.equal(await field(page).inputValue(), "");
    for (const side of ["top", "bottom"]) for (const control of [cross, pencil]) assert.equal(await control(page, side).isVisible(), false);
  },

  async "nothing can be corrected while somebody speaks"({open, servers}) {
    servers.hears = {text: said.es.short, language: "es"};
    const page = await open({hears: [.3, "speech", 20]});
    await page.locator(".talk").first().click();
    await until(async () => await words(page, "top").textContent() === said.es.short, "the words");
    assert.equal(await pencil(page, "top").isVisible(), false);
    await words(page, "top").click();
    assert.equal(await sheet(page).isVisible(), false);
    await page.locator(".talk").first().click();
    await until(async () => await pencil(page, "top").isVisible(), "the pencil");
  },
};
cases["nothing can be corrected while somebody speaks"].microphone = true;

export default cases;

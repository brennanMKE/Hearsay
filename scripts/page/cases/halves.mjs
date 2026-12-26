// Turning the top half around (0026).

import assert from "node:assert/strict";
import {said} from "../said.mjs";
import {stored} from "../stored.mjs";
import {fourteen} from "./choose.mjs";
import {checkLayout} from "./screen.mjs";

const small = {width: 320, height: 568};
const phones = {small, usual: {width: 390, height: 844}, sideways: {width: 844, height: 390}};
const pairs = {"es-en": {top: "es", bottom: "en"}, "ar-en": {top: "ar", bottom: "en"}};

const part = (page, side, name) => page.locator(`.half[data-side=${side}] .${name}`);
const turn = (page) => page.locator(".turn");
const list = (page, side) => page.locator(`.choice[data-side=${side}] .choices`);
const calmly = (page) => page.waitForTimeout(450); // as in choose.mjs
const box = async (locator) => {
  const {x, y, width, height} = await locator.boundingBox();
  return {left: x, top: y, right: x + width, bottom: y + height, x: x + width / 2, y: y + height / 2};
};
/** Whether an element is upside down on the screen, with everything around it. */
const upsideDown = (locator) => locator.evaluate((e) => {
  let whole = new DOMMatrix();
  for (let at = e; at; at = at.parentElement) whole = new DOMMatrix(getComputedStyle(at).transform).multiply(whole);
  return Math.round(whole.a) === -1 && Math.round(whole.d) === -1;
});

const cases = {};

for (const [pairName, pair] of Object.entries(pairs)) {
  for (const [phoneName, viewport] of Object.entries(phones)) {
    cases[`turned around, ${pairName}, ${phoneName} phone`] = async ({open, say, shot}) => {
      const page = await open({...viewport, pair});
      const file = `turned-${pairName}-${phoneName}`;
      await checkLayout(page);
      assert.equal(await upsideDown(part(page, "top", "words")), false, "it starts turned");
      await turn(page).click();
      await checkLayout(page);
      await shot(page, `${file}-empty`);
      await say(page, "bottom", said.en.answer, said[pair.top].long);
      await checkLayout(page);
      await shot(page, `${file}-long`);
      await say(page, "bottom", said.en.answer, said[pair.top].short);
      await checkLayout(page);
      await shot(page, `${file}-short`);

      // All of it turned, and only it. Its own word on the strip turns too.
      for (const name of ["name", "talk", "words"]) {
        assert.equal(await upsideDown(part(page, "top", name)), true, `${name} did not turn`);
        assert.equal(await upsideDown(part(page, "bottom", name)), false, `the bottom ${name} turned`);
      }
      assert.equal(await upsideDown(page.locator(".clear [data-side=top]")), true);
      assert.equal(await upsideDown(page.locator(".clear [data-side=bottom]")), false);

      // The person opposite has the same picture as the other one, turned.
      const {width, height} = viewport;
      const top = await box(part(page, "top", "talk")), bottom = await box(part(page, "bottom", "talk"));
      assert.ok(Math.abs(top.x - (width - bottom.x)) < 2 && Math.abs(top.y - (height - bottom.y)) < 2, "the talk buttons are not opposite each other");
      assert.ok(top.bottom <= (await box(part(page, "top", "speech"))).top, "the talk button is not at the outer edge");
    };
  }
}

Object.assign(cases, {
  async "the phone remembers that it is turned, as one fixed word"({open}) {
    const page = await open();
    const kept = async () => (await stored(page)).local["hearsay.turned"];
    assert.equal(await kept(), undefined);
    assert.equal(await turn(page).getAttribute("aria-pressed"), "false");
    assert.equal(await turn(page).getAttribute("aria-label"), "Turn the top half around");
    await turn(page).click();
    assert.equal(await kept(), "yes");
    await page.reload();
    assert.equal(await turn(page).getAttribute("aria-pressed"), "true");
    assert.equal(await upsideDown(part(page, "top", "talk")), true);
    await turn(page).click();
    assert.equal(await kept(), undefined);
    await page.reload();
    assert.equal(await upsideDown(part(page, "top", "talk")), false);
    await page.evaluate(() => localStorage.setItem("hearsay.turned", "something else"));
    await page.reload();
    assert.equal(await upsideDown(part(page, "top", "talk")), false);
    await page.evaluate(() => localStorage.removeItem("hearsay.turned"));
  },

  async "turning works where storage is blocked"({open}) {
    const page = await open({prepare: (page) => page.addInitScript(() => {
      Object.defineProperty(window, "localStorage", {get() { throw new DOMException("blocked", "SecurityError"); }});
    })});
    await turn(page).click();
    assert.equal(await upsideDown(part(page, "top", "talk")), true);
    await page.close(); // what the runner checks at the end needs storage
  },

  async "a turned half: its list of languages, scrolling and keyboard"({open, say, shot}) {
    const page = await open({...small, prepare: fourteen});
    await page.waitForLoadState("networkidle");
    await turn(page).click();
    await say(page, "bottom", said.en.answer, said.es.long);

    // More words are below for the reader, which is up on the screen.
    const speech = part(page, "top", "speech");
    assert.equal(await speech.getAttribute("data-below"), "");
    await speech.focus();
    await page.keyboard.press("End");
    await page.waitForFunction(() => {
      const e = document.querySelector(".half[data-side=top] .speech");
      return e.hasAttribute("data-above") && !e.hasAttribute("data-below");
    });

    const name = part(page, "top", "name").locator("button");
    // The list, and the question before words are lost.
    await name.click();
    await shot(page, "turned-list");
    const cross = await box(page.locator(".choice[data-side=top] .round"));
    assert.ok(cross.top >= (await box(list(page, "top"))).bottom - 1, "the cross did not turn with the list");
    await calmly(page);
    await list(page, "top").getByRole("button", {name: "العربية"}).click();
    await shot(page, "turned-question");
    await calmly(page);
    await page.locator(".choice[data-side=top] .pill").last().click();
    assert.equal(await part(page, "top", "name").textContent(), "العربية");
  },

  async "a finger scrolls a turned half the way it moves"({open, say, browserName}) {
    if (browserName !== "chromium") return; // only Chromium can make up a finger
    const page = await open({...small, hasTouch: true, isMobile: true});
    await turn(page).click();
    await say(page, "bottom", said.en.answer, said.es.long);
    const {x, y} = await box(part(page, "top", "speech"));
    const browser = await page.context().newCDPSession(page);
    const drag = (yDistance) => browser.send("Input.synthesizeScrollGesture", {x, y, yDistance, gestureSourceType: "touch", speed: 400, preventFling: true});
    const at = () => part(page, "top", "speech").evaluate((e) => e.scrollTop);
    await drag(60); // down on the screen, which is up for the reader opposite
    const first = await at();
    assert.ok(first > 20, `it moved to ${first}`);
    await drag(-40);
    assert.ok(await at() < first - 10);
  },

  async "the small symbols stay secondary to the talk button"({open, say, shot}) {
    const page = await open({...small});
    await say(page, "top", said.es.short, said.en.short);
    const area = (locator) => locator.evaluate((e) => e.offsetWidth * e.offsetHeight);
    const talk = await area(part(page, "bottom", "talk"));
    for (const other of [turn(page)]) assert.ok(await area(other) * 3 < talk);
    // The third column of the bar is free, for two symbols of 44 px.
    const free = await part(page, "bottom", "bar").evaluate((e) => e.getBoundingClientRect().right - e.querySelector(".talk").getBoundingClientRect().right);
    assert.ok(free >= 8 + 2 * 44, `${free} px are free`);
    assert.ok(Math.abs((await box(page.locator(".clear"))).x - 160) < 2, "the clear button is not in the middle");
    await shot(page, "not-turned-small");
  },
});

export default cases;

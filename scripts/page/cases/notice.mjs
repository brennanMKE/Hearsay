// The notice about privacy, mistakes and the computer voice (0021).

import assert from "node:assert/strict";
import {languages as written, say as text} from "../../../web/strings.js";
import {said} from "../said.mjs";
import {stored} from "../stored.mjs";

const small = {width: 320, height: 568};
const phones = {small, usual: {}, sideways: {width: 844, height: 390}, "small sideways": {width: 568, height: 320}};

const dialog = (page) => page.locator(".notice");
const accept = (page) => page.locator(".accept");
const about = (page) => page.locator(".about");
const told = (page, side) => page.locator(`.notice section[data-side=${side}] li span`).evaluateAll((all) => all.map((e) => e.dataset.message));
const accepted = async (page) => (await stored(page)).local["hearsay.notice"];
const turns = (page) => page.evaluate(async () => (await import("/app.js")).conversation.turns.length);
const calmly = (page) => page.waitForTimeout(450); // longer than a second tap by accident
const largerText = (page) => page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
const answered = (page) => page.waitForFunction(async () => (await import("/offers.js")).translatedBy() !== undefined);

/** The server's answer, with another word for who translates. */
const hostedBy = (hosted) => (page) => page.route("**/api/languages", (route) => route.fulfill({
  json: {languages: written.map((code) => ({code, voices: []})), voices_known: true, hosted},
}));

const local = ["translates", "notSaved", "mistakes", "computerVoice"];
const hosted = (message) => ["translates", "notSaved", message, "mistakes", "computerVoice"];

/** Fails if the button or a sentence is cut off or can't be reached. */
export async function checkNotice(page) {
  const found = await page.evaluate(() => {
    const box = (e) => e.getBoundingClientRect().toJSON();
    const root = document.scrollingElement;
    return {
      width: innerWidth, height: innerHeight, accept: box(document.querySelector(".accept")),
      scrolls: root.scrollHeight > innerHeight || root.scrollWidth > innerWidth,
      lists: [...document.querySelectorAll(".notice ul")].map((list) => ({
        ...box(list), hidden: list.scrollHeight - list.clientHeight, sideways: list.scrollWidth - list.clientWidth,
        marked: list.hasAttribute("data-below"), keyboard: list.tabIndex === 0,
        cut: [...list.querySelectorAll("span")].filter((e) => e.scrollWidth > e.clientWidth + 1).length,
      })),
    };
  });
  const {accept: button, width, height, lists} = found;
  assert.equal(found.scrolls, false, "the page scrolls");
  assert.ok(button.left >= 0 && button.top >= 0 && button.right <= width && button.bottom <= height, "the button is off the screen");
  assert.ok(button.height >= 44 && button.width >= 44, "the button is too small to tap");
  for (const list of lists) {
    assert.ok(list.right <= button.left || list.left >= button.right || list.bottom <= button.top || list.top >= button.bottom, "the button covers the sentences");
    assert.ok(list.sideways <= 0 && list.cut === 0, "a sentence is too wide");
    if (list.hidden > 1) assert.ok(list.marked && list.keyboard, "nothing shows that there is more");
  }
  return Math.max(...lists.map(({hidden}) => hidden));
}

export default {
  async "notice: it shows after both languages are chosen, one tap accepts it, once per phone"({open, shot}) {
    const page = await open({...small, pair: null, locale: "es-MX", notice: true});
    const arabic = page.locator(".choice[data-side=top]").getByRole("button", {name: "العربية"});
    await arabic.waitFor();
    assert.equal(await dialog(page).isVisible(), false);
    assert.equal(await about(page).isVisible(), false);
    await calmly(page);
    const {x, y} = await arabic.boundingBox();
    await page.mouse.click(x + 5, y + 5);
    await accept(page).waitFor();
    assert.deepEqual([await told(page, "top"), await told(page, "bottom")], [local, local]);
    const half = (side) => page.locator(`.notice section[data-side=${side}]`);
    assert.deepEqual([await half("top").getAttribute("lang"), await half("top").getAttribute("dir")], ["ar", "rtl"]);
    assert.deepEqual([await half("bottom").getAttribute("lang"), await half("bottom").getAttribute("dir")], ["es", "ltr"]);
    assert.ok((await half("bottom").textContent()).includes(text("es", "notSaved")));
    await shot(page, "notice-first");

    // A second tap by accident accepts nothing.
    const button = await accept(page).boundingBox();
    await page.evaluate(() => document.querySelector(".notice").close()); // it comes back by itself, as new
    await accept(page).waitFor();
    await page.mouse.click(button.x + 10, button.y + 10);
    assert.equal(await dialog(page).isVisible(), true);
    assert.equal(await accepted(page), undefined);

    await calmly(page);
    await accept(page).click();
    assert.equal(await dialog(page).isVisible(), false);
    assert.equal(await accepted(page), "local");
    assert.equal(await page.locator(".talk:visible").count(), 2);
    assert.equal(await page.locator(":focus-visible").count(), 0, "a ring is left after a tap");
    await shot(page, "notice-accepted");
    await page.reload();
    await answered(page);
    assert.equal(await dialog(page).isVisible(), false);
  },

  async "notice: it fits every phone, in every language and wording"({open, shot}) {
    for (const [name, viewport] of Object.entries(phones)) {
      for (const by of ["none", "anthropic"]) {
        const page = await open({...viewport, pair: {top: "ar", bottom: "es"}, colorScheme: name === "sideways" ? "dark" : "light", notice: true, prepare: hostedBy(by)});
        await accept(page).waitFor();
        const hidden = await checkNotice(page);
        if (name !== "small sideways") assert.ok(hidden <= 1, `${name}, ${by}: not everything is in sight`);
        await shot(page, `notice-${name.replace(" ", "-")}-${by}`);
        if (name === "small") {
          await page.evaluate(() => { document.documentElement.style.fontSize = "17px"; }); // an iPhone's usual size
          await page.waitForTimeout(100); // the text gets its size again
          assert.ok(await checkNotice(page) <= 1, `${by}: not everything is in sight on an iPhone`);
        }
        await largerText(page);
        await page.waitForFunction(() => [...document.querySelectorAll(".notice ul")].every((list) => list.scrollHeight <= list.clientHeight + 1 || list.hasAttribute("data-below")));
        await checkNotice(page);
        await shot(page, `notice-${name.replace(" ", "-")}-${by}-larger-text`);
        await page.context().close();
      }
    }
    const english = await open({...small, notice: true, prepare: hostedBy("anthropic")});
    await accept(english).waitFor();
    assert.ok(await checkNotice(english) <= 1);
    await shot(english, "notice-english");
  },

  async "notice: it says who gets the words"({open}) {
    for (const [by, message] of [["anthropic", "sentToAnthropic"], ["company", "sentToCompany"], ["", "maybeSent"], [undefined, "maybeSent"], ["https://x", "maybeSent"]]) {
      const page = await open({notice: true, prepare: hostedBy(by)});
      await accept(page).waitFor();
      assert.deepEqual(await told(page, "top"), hosted(message), String(by));
      assert.ok((await dialog(page).textContent()).includes(text("en", message)));
      await calmly(page);
      await accept(page).click();
      assert.equal(await accepted(page), "hosted");
    }
  },

  async "notice: no answer from the server, or a slow one"({open, allow}) {
    allow(/Failed to load resource|blocked .*api\/languages/i);
    const down = await open({notice: true, prepare: (page) => page.route("**/api/languages", (route) => route.fulfill({status: 502, body: ""}))});
    await accept(down).waitFor();
    assert.deepEqual(await told(down, "bottom"), hosted("maybeSent"));

    let go;
    const ready = new Promise((done) => { go = done; });
    const slow = await open({notice: true, prepare: (page) => page.route("**/api/languages", async (route) => { await ready; await route.fallback(); })});
    // It covers the page at once, and can't be accepted before it says everything.
    assert.equal(await dialog(slow).isVisible(), true);
    assert.equal(await accept(slow).isVisible(), false);
    assert.deepEqual(await told(slow, "bottom"), local);
    await accept(slow).waitFor();
    assert.deepEqual(await told(slow, "bottom"), hosted("maybeSent"));
    go();
    await answered(slow);
    assert.deepEqual(await told(slow, "bottom"), hosted("maybeSent"), "it changed while people read it");
  },

  async "notice: it comes again if the words now go to a company"({open, say}) {
    let by = "none", go = () => {};
    let ready = Promise.resolve();
    const page = await open({notice: true, prepare: (page) => page.route("**/api/languages", async (route) => {
      await ready;
      await route.fulfill({json: {languages: written.map((code) => ({code, voices: []})), voices_known: true, hosted: by}});
    })});
    await accept(page).waitFor();
    await calmly(page);
    await accept(page).click();
    assert.equal(await accepted(page), "local");

    by = "anthropic";
    ready = new Promise((done) => { go = done; });
    await page.reload();
    assert.equal(await dialog(page).isVisible(), false);
    await say(page, "top", said.es.short, said.en.short);
    go();
    await accept(page).waitFor();
    assert.deepEqual(await told(page, "top"), hosted("sentToAnthropic"));
    assert.equal(await turns(page), 0, "the old conversation goes on under the new notice");
    await calmly(page);
    await accept(page).click();
    assert.equal(await accepted(page), "hosted");

    // That covers less, too.
    for (by of ["none", "anthropic", ""]) {
      await page.reload();
      await answered(page);
      assert.equal(await dialog(page).isVisible(), false, by);
    }
  },

  async "notice: the symbol opens it again, and the conversation stays"({open, say, shot}) {
    const page = await open(small);
    await answered(page);
    assert.equal(await dialog(page).isVisible(), false);
    await say(page, "top", said.es.short, said.en.short);
    const [symbol, clear] = [await about(page).boundingBox(), await page.locator(".clear").boundingBox()];
    assert.ok(symbol.width >= 44 && symbol.height >= 44 && symbol.x >= 0 && symbol.x + symbol.width <= clear.x);
    assert.ok(Math.abs(clear.x + clear.width / 2 - small.width / 2) < 1, "the clear button is not in the middle");
    await shot(page, "notice-symbol");
    await about(page).click();
    // What it says is true now, not what was accepted once.
    assert.deepEqual(await told(page, "bottom"), local);
    await calmly(page);
    await accept(page).click();
    assert.equal(await dialog(page).isVisible(), false);
    assert.equal(await turns(page), 1);
    assert.equal(await accepted(page), "hosted", "the wider yes was forgotten");

    const sideways = await open({...phones.sideways});
    await say(sideways, "top", said.es.short, said.en.short);
    await shot(sideways, "notice-symbol-sideways");
    const beside = await about(sideways).boundingBox();
    assert.ok(beside.y + beside.height <= phones.sideways.height);
  },

  async "notice: opening it stops the microphone"({open}) {
    const page = await open({before: () => {
      MediaDevices.prototype.getUserMedia = () => new Promise(() => {}); // never answers
    }});
    const state = () => page.locator(".half[data-side=top] .talk").getAttribute("data-state");
    await page.locator(".half[data-side=top] .talk").click();
    assert.equal(await state(), "starting");
    await about(page).click();
    assert.equal(await state(), "idle");
  },

  async "notice: accepting may start sound, inside the tap"({open}) {
    const page = await open({notice: true});
    await accept(page).waitFor();
    // createNotice on the same page, with a hook of our own.
    await page.evaluate(async () => {
      const {createNotice} = await import("/notice.js");
      const {conversation} = await import("/app.js");
      globalThis.taps = [];
      createNotice(document, conversation, {translatedBy: () => "none", onAccept: () => taps.push([event?.type, navigator.userActivation?.isActive ?? true])});
    });
    await calmly(page);
    await accept(page).click();
    assert.deepEqual(await page.evaluate(() => taps), [["click", true]]);
  },

  async "notice: with a keyboard and a screen reader"({open}) {
    const page = await open({...small, pair: {top: "es", bottom: "en"}, notice: true});
    await accept(page).waitFor();
    const named = page.getByRole("dialog", {name: `${text("es", "about")} ${text("en", "about")}`});
    assert.equal(await named.count(), 1);
    assert.equal(await named.getByRole("listitem").count(), 8);
    assert.equal(await named.getByRole("list").count(), 2);
    assert.ok(await dialog(page).evaluate((e) => e === document.activeElement), "reading does not start at the top");
    // Nothing behind it can be reached, and Escape does not get around it.
    for (let i = 0; i < 3; i++) await page.keyboard.press("Escape");
    await page.waitForTimeout(100); // Chromium closes it the second time, and it comes back
    assert.equal(await dialog(page).isVisible(), true);
    assert.equal(await accepted(page), undefined);
    await accept(page).focus();
    await page.keyboard.press("Enter");
    assert.equal(await dialog(page).isVisible(), false);
    assert.equal(await accepted(page), "local");

    const symbol = page.getByRole("button", {name: `${text("es", "about")} ${text("en", "about")}`});
    await symbol.focus();
    await page.keyboard.press("Enter");
    assert.equal(await dialog(page).isVisible(), true);
    await page.keyboard.press("Escape");
    assert.equal(await dialog(page).isVisible(), false);
    assert.ok(await about(page).evaluate((e) => e === document.activeElement), "the focus did not return");
  },

  async "notice: blocked storage still lets people talk"({open}) {
    const page = await open({notice: true, before: () => {
      Object.defineProperty(window, "localStorage", {get() { throw new DOMException("blocked", "SecurityError"); }});
    }});
    await accept(page).waitFor();
    await calmly(page);
    await accept(page).click();
    await page.evaluate(async () => (await import("/app.js")).conversation.empty());
    assert.equal(await dialog(page).isVisible(), false);
    await page.close(); // what the runner checks at the end needs storage
  },
};

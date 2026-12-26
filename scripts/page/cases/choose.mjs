// Choosing the two languages (0016).

import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {messages} from "../../../web/strings.js";
import {said} from "../said.mjs";
import {stored} from "../stored.mjs";

const small = {width: 320, height: 568};
const sideways = {width: 844, height: 390};

const half = (page, side) => page.locator(`.half[data-side=${side}]`);
const panel = (page, side) => page.locator(`.choice[data-side=${side}]`);
const name = (page, side) => half(page, side).locator(".name button");
const words = (page, side) => half(page, side).locator(".words").textContent();
const listed = (page, side) => panel(page, side).locator(".choices button");
const option = (page, side, text) => panel(page, side).getByRole("button", {name: text, exact: true});
const pair = (page) => page.evaluate(async () => (await import("/app.js")).conversation.languages);
/** Without the notice, which the runner accepts. */
const remembered = async (page) => {
  const {"hearsay.notice": _, ...local} = (await stored(page)).local;
  return local;
};
const focused = (page) => page.evaluate(() => document.activeElement.textContent.trim());

/** Longer than a second tap by accident would take. */
const calmly = (page) => page.waitForTimeout(450);

// The other languages of 0022, with only their names. The rest is a stand-in.
const names = {
  cs: "Čeština", de: "Deutsch", fa: "فارسی", fr: "Français", hi: "हिन्दी", it: "Italiano",
  ko: "한국어", pt: "Português", ru: "Русский", uk: "Українська", zh: "中文",
};
export async function fourteen(page) {
  const source = readFileSync(new URL("../../../web/strings.js", import.meta.url), "utf8");
  const blank = Object.fromEntries(messages.map((message) => [message, "…"]));
  const more = Object.entries(names).map(([code, name]) =>
    `${code}: ${JSON.stringify({dir: code === "fa" ? "rtl" : "ltr", checked: false, text: {...blank, name}})},`);
  const body = source.replace("const written = {", (start) => `${start}\n${more.join("\n")}`);
  assert.notEqual(body, source);
  await page.route("**/strings.js", (route) => route.fulfill({contentType: "text/javascript", body}));
}

const offering = (...codes) => (page) => page.route("**/api/languages", (route) => route.fulfill({
  json: {languages: codes.map((code) => ({code, voices: []})), voices_known: true},
}));

/** Fails if a name or button in an open list is cut off, small or off the screen. */
async function checkList(page, side) {
  const found = await panel(page, side).evaluate((panel) => {
    const list = panel.querySelector(".choices");
    const outer = panel.getBoundingClientRect(), root = document.scrollingElement;
    return {
      outer: outer.toJSON(), width: innerWidth, height: innerHeight,
      scrolls: root.scrollHeight > innerHeight || root.scrollWidth > innerWidth,
      sideways: list.scrollWidth > list.clientWidth,
      hidden: list.scrollHeight - list.clientHeight,
      names: [...list.querySelectorAll("button")].map((button) => {
        const {width, height, left, right} = button.getBoundingClientRect();
        const range = document.createRange();
        range.selectNodeContents(button);
        const text = range.getBoundingClientRect();
        return {name: button.textContent, width, height, left, right, lines: new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size, inside: text.left >= left && text.right <= right};
      }),
    };
  });
  assert.equal(found.scrolls, false, "the page scrolls");
  assert.equal(found.sideways, false, "the list scrolls sideways");
  assert.ok(found.outer.top >= 0 && found.outer.bottom <= found.height + .5);
  for (const each of found.names) {
    assert.ok(each.width >= 44 && each.height >= 44, `${each.name} is too small to tap`);
    assert.ok(each.left >= 0 && each.right <= found.width, `${each.name} is off the screen`);
    assert.ok(each.inside && each.lines === 1, `${each.name} is broken or cut off`);
  }
  return found;
}

export default {
  async "first open: the phone's language is chosen, the other person taps theirs"({open, shot}) {
    const page = await open({...small, pair: null, locale: "es-MX"});
    await listed(page, "top").first().waitFor();
    assert.deepEqual(await pair(page), {top: "", bottom: "es"});
    assert.equal(await panel(page, "bottom").isVisible(), false);
    assert.equal(await words(page, "bottom"), "La otra persona elige su idioma");
    assert.deepEqual(await listed(page, "top").allTextContents(), ["English", "Español", "العربية"]);
    assert.equal(await page.locator(".talk:visible").count(), 0, "nobody can talk yet");
    assert.deepEqual(await remembered(page), {}, "half a pair was stored");
    await checkList(page, "top");
    await shot(page, "choose-first");
    await calmly(page);
    await option(page, "top", "العربية").click();
    assert.deepEqual(await pair(page), {top: "ar", bottom: "es"});
    assert.equal(await page.locator(".choice:visible").count(), 0);
    assert.equal(await page.locator(".talk:visible").count(), 2);
    assert.equal(await words(page, "bottom"), "Toque y hable");
    assert.deepEqual(await remembered(page), {"hearsay.languages": "ar-es"});
  },

  async "a phone in another language: both choose"({open, shot}) {
    const page = await open({...small, pair: null, locale: "sv-SE", prepare: fourteen});
    await listed(page, "bottom").first().waitFor();
    assert.equal(await page.locator(".choice:visible").count(), 2);
    await checkList(page, "top");
    await checkList(page, "bottom");
    await shot(page, "choose-both");
    await calmly(page);
    await option(page, "bottom", "Español").click();
    assert.equal(await panel(page, "bottom").isVisible(), false);
    await calmly(page);
    // The other person takes the same: then this side is asked again.
    await option(page, "top", "Español").click();
    assert.deepEqual(await pair(page), {top: "es", bottom: ""});
    await calmly(page);
    await option(page, "bottom", "Français").click();
    assert.deepEqual(await pair(page), {top: "es", bottom: "fr"});
  },

  async "the phone's second language counts if the first is not on offer"({open}) {
    const page = await open({pair: null, prepare: (page) => page.addInitScript(() => {
      Object.defineProperty(Navigator.prototype, "languages", {get: () => ["sv-SE", "AR-eg", "en"]});
    })});
    assert.deepEqual(await pair(page), {top: "", bottom: "ar"});
  },

  async "a wrong guess can be changed before the other person chooses"({open}) {
    const page = await open({pair: null, locale: "en-US"});
    await listed(page, "top").first().waitFor();
    await calmly(page);
    await name(page, "bottom").click();
    await calmly(page);
    await option(page, "bottom", "العربية").click();
    assert.deepEqual(await pair(page), {top: "", bottom: "ar"});
    assert.equal(await panel(page, "top").isVisible(), true);
  },

  async "the phone remembers the pair, and a link wins once"({open, address}) {
    const page = await open({pair: null, locale: "en-US"});
    await listed(page, "top").first().waitFor();
    await calmly(page);
    await option(page, "top", "Español").click();
    await page.reload();
    assert.deepEqual(await pair(page), {top: "es", bottom: "en"});
    assert.equal(await page.locator(".choice:visible").count(), 0);

    await page.goto(`${address}?languages=AR-en`);
    assert.deepEqual(await pair(page), {top: "ar", bottom: "en"});
    assert.equal(page.url(), address, "the link stays in the address");
    // A later choice is kept when the page loads again.
    await name(page, "top").click();
    await calmly(page);
    await option(page, "top", "Español").click();
    await page.reload();
    assert.deepEqual(await pair(page), {top: "es", bottom: "en"});
  },

  async "a wrong link or a wrong memory is ignored"({open, address}) {
    const page = await open({pair: {top: "ar", bottom: "es"}});
    for (const wrong of ["", "en", "en-en", "xx-en", "en-es-ar", "sv-en", "__proto__-en", "%3Cb%3E-en", "constructor-en"]) {
      await page.goto(`${address}?languages=${wrong}`);
      assert.deepEqual(await pair(page), {top: "ar", bottom: "es"}, wrong);
      assert.equal(page.url(), address);
    }
    for (const wrong of ["", "es-es", "<b>-en", "xx-en", "{}"]) {
      await page.evaluate((wrong) => localStorage.setItem("hearsay.languages", wrong), wrong);
      await page.reload();
      assert.equal((await pair(page)).top, "", wrong);
    }
    await page.evaluate(() => localStorage.clear());
  },

  async "closing an old tab keeps the choice of a newer one"({open, address}) {
    const page = await open();
    const newer = await page.context().newPage();
    await newer.goto(`${address}?languages=ar-en`);
    await page.close({runBeforeUnload: true});
    assert.deepEqual(await remembered(newer), {"hearsay.languages": "ar-en"});
    await newer.reload();
    assert.deepEqual(await pair(newer), {top: "ar", bottom: "en"});
  },

  async "blocked storage: the address keeps the pair"({open, address}) {
    const page = await open({pair: null, locale: "en-US", prepare: (page) => page.addInitScript(() => {
      Object.defineProperty(window, "localStorage", {get() { throw new DOMException("blocked", "SecurityError"); }});
    })});
    await listed(page, "top").first().waitFor();
    await calmly(page);
    await option(page, "top", "Español").click();
    assert.equal(page.url(), `${address}?languages=es-en`);
    await page.reload();
    assert.deepEqual(await pair(page), {top: "es", bottom: "en"});
    await page.close(); // what the runner checks at the end needs storage
  },

  async "tapping a name changes that half"({open, shot}) {
    const page = await open(small);
    await page.waitForLoadState("networkidle");
    await name(page, "bottom").click();
    assert.equal(await option(page, "bottom", "English").getAttribute("aria-current"), "true");
    await checkList(page, "bottom");
    await shot(page, "choose-change");
    await calmly(page);
    await option(page, "bottom", "العربية").click();
    assert.deepEqual(await pair(page), {top: "es", bottom: "ar"});
    assert.equal(await half(page, "bottom").getAttribute("dir"), "rtl");
    assert.deepEqual(await remembered(page), {"hearsay.languages": "es-ar"});
    // The other side's language swaps the two.
    await calmly(page);
    await name(page, "top").click();
    await calmly(page);
    await option(page, "top", "العربية").click();
    assert.deepEqual(await pair(page), {top: "ar", bottom: "es"});
  },

  async "changing asks before it clears a conversation"({open, say, shot}) {
    const page = await open(small);
    await page.waitForLoadState("networkidle");
    await say(page, "top", said.es.short, said.en.short);
    const turns = () => page.evaluate(async () => (await import("/app.js")).conversation.turns.length);

    // The same language again changes nothing.
    await name(page, "top").click();
    await calmly(page);
    await option(page, "top", "Español").click();
    assert.equal(await panel(page, "top").isVisible(), false);
    assert.equal(await turns(), 1);

    await calmly(page);
    await name(page, "top").click();
    await calmly(page);
    await option(page, "top", "العربية").click();
    assert.deepEqual([await turns(), await pair(page)], [1, {top: "es", bottom: "en"}]);
    // It asks in the language that was just chosen.
    assert.ok((await panel(page, "top").textContent()).includes("سيتم مسح المحادثة"));
    assert.equal(await panel(page, "top").getAttribute("dir"), "rtl");
    assert.equal(await focused(page), "رجوع");
    await shot(page, "choose-question");
    await calmly(page);
    await option(page, "top", "رجوع").click();
    await calmly(page);
    await page.locator(".talk").last().click({force: true}); // beside the list
    assert.equal(await page.locator(".choice:visible").count(), 0);
    assert.deepEqual([await turns(), await pair(page)], [1, {top: "es", bottom: "en"}]);
    assert.equal(await words(page, "bottom"), said.en.short);

    await calmly(page);
    await name(page, "top").click();
    await calmly(page);
    await option(page, "top", "العربية").click();
    await calmly(page);
    await option(page, "top", "مسح").click();
    assert.deepEqual([await turns(), await pair(page)], [0, {top: "ar", bottom: "en"}]);
  },

  async "a second tap by accident does nothing"({open, say}) {
    const page = await open();
    await page.waitForLoadState("networkidle");
    await say(page, "top", said.es.short, said.en.short);
    await name(page, "top").click();
    await calmly(page);
    // On the place where the answers appear, and on every other.
    const {x, y} = await option(page, "top", "العربية").boundingBox();
    await page.mouse.click(x + 5, y + 5);
    const yes = await option(page, "top", "مسح").boundingBox();
    await page.mouse.click(yes.x + 10, yes.y + 10);
    assert.deepEqual(await pair(page), {top: "es", bottom: "en"});
    assert.equal(await panel(page, "top").isVisible(), true);
  },

  async "with a keyboard"({open, say}) {
    const page = await open();
    await page.waitForLoadState("networkidle");
    await name(page, "top").focus();
    await page.keyboard.press("Enter");
    assert.equal(await focused(page), "Español");
    assert.ok(await page.evaluate(() => document.activeElement.matches(":focus-visible")));
    await page.keyboard.press("Escape");
    assert.equal(await panel(page, "top").isVisible(), false);
    assert.ok(await name(page, "top").evaluate((e) => e === document.activeElement), "the focus did not return");
    await page.keyboard.press("Enter");
    await option(page, "top", "العربية").focus();
    await page.keyboard.press("Enter");
    assert.deepEqual(await pair(page), {top: "ar", bottom: "en"});
    assert.ok(await name(page, "top").evaluate((e) => e === document.activeElement), "the focus did not return");
  },

  async "for a screen reader"({open}) {
    const page = await open();
    await page.waitForLoadState("networkidle");
    assert.equal(await name(page, "top").getAttribute("aria-haspopup"), "dialog");
    await name(page, "top").click();
    const dialog = page.getByRole("dialog", {name: "Elija su idioma"});
    assert.equal(await dialog.getAttribute("lang"), "es");
    assert.equal(await dialog.getByRole("listitem").count(), 3);
    assert.equal(await dialog.getByRole("button", {name: "Volver"}).count(), 1);
    const arabic = option(page, "top", "العربية");
    assert.deepEqual([await arabic.getAttribute("lang"), await arabic.getAttribute("dir")], ["ar", "rtl"]);
    // Nothing else can be reached while it is open.
    assert.equal(await page.getByRole("button", {name: "Speak", exact: true}).evaluateAll((all) => all.filter((e) => !e.closest("[inert]")).length), 0);
    await calmly(page);
    await dialog.getByRole("button", {name: "Volver"}).click();
    assert.equal(await page.locator("[inert]:visible").count(), 0);
  },

  async "14 languages, small phone"({open, shot}) {
    const page = await open({...small, pair: null, locale: "en-US", prepare: fourteen});
    await listed(page, "top").first().waitFor();
    assert.equal(await listed(page, "top").count(), 14);
    const {hidden} = await checkList(page, "top");
    assert.ok(hidden <= 1, "not all 14 are in sight");
    await shot(page, "choose-14-small");
    // An iPhone's usual text is 17px, not 16.
    await page.evaluate(() => { document.documentElement.style.fontSize = "17px"; });
    assert.ok((await checkList(page, "top")).hidden <= 1, "not all 14 are in sight on an iPhone");
    // Text twice as large: it scrolls, and shows that it does.
    await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
    await page.waitForFunction(() => document.querySelector(".choice[data-side=top] .choices").scrollHeight > 400);
    await checkList(page, "top");
    await shot(page, "choose-14-larger-text");
    await calmly(page);
    await option(page, "top", "中文").click();
    assert.deepEqual(await pair(page), {top: "zh", bottom: "en"});
    // The chosen one is in sight when the list opens again.
    await calmly(page);
    await name(page, "top").click();
    const outer = await panel(page, "top").boundingBox(), chosen = await option(page, "top", "中文").boundingBox();
    assert.ok(chosen.y >= outer.y && chosen.y + chosen.height <= outer.y + outer.height + .5, "the chosen one is out of sight");
    await shot(page, "choose-14-larger-text-change");
  },

  async "14 languages, other phones"({open, shot}) {
    for (const [file, viewport] of Object.entries({usual: {}, sideways})) {
      const page = await open({...viewport, pair: null, locale: "fa-IR", colorScheme: "dark", prepare: fourteen});
      await listed(page, "top").first().waitFor();
      assert.deepEqual(await pair(page), {top: "", bottom: "fa"});
      assert.ok((await checkList(page, "top")).hidden <= 1);
      await shot(page, `choose-14-${file}`);
      await calmly(page);
      await name(page, "bottom").click();
      await checkList(page, "bottom");
      await shot(page, `choose-14-${file}-change`);
    }
  },

  async "every language's name fits its half"({open, shot}) {
    for (const [top, bottom] of [["uk", "pt"], ["zh", "fr"], ["hi", "it"]]) {
      const page = await open({...small, pair: {top, bottom}, prepare: fourteen});
      assert.deepEqual(await pair(page), {top, bottom});
      for (const side of ["top", "bottom"]) {
        const lines = await name(page, side).evaluate((e) => {
          const range = document.createRange();
          range.selectNodeContents(e);
          return {rows: range.getClientRects().length, over: e.scrollWidth - e.clientWidth, height: e.offsetHeight};
        });
        assert.ok(lines.rows === 1 && lines.over <= 0 && lines.height >= 44, JSON.stringify({top, bottom, side, lines}));
      }
      await shot(page, `choose-names-${top}`);
    }
  },

  async "only what the server offers and the page is written in"({open}) {
    const page = await open({pair: null, locale: "en-US", prepare: offering("ar", "en", "fr")});
    await listed(page, "top").first().waitFor();
    assert.deepEqual(await listed(page, "top").allTextContents(), ["English", "العربية"]);
    // One that was remembered or linked, but is no longer on offer.
    const other = await open({pair: {top: "es", bottom: "en"}, prepare: offering("ar", "en")});
    await listed(other, "top").first().waitFor();
    assert.deepEqual(await pair(other), {top: "", bottom: "en"});
  },

  async "no list from the server: try again"({open, allow, shot}) {
    allow(/Failed to load resource|blocked .*api\/languages/i);
    let works = false;
    const page = await open({...small, pair: null, locale: "es-ES", prepare: (page) => page.route("**/api/languages", (route) => (works ? route.fallback() : route.fulfill({status: 502, body: "<html>"})))});
    const again = option(page, "top", "Intentar de nuevo");
    await again.waitFor();
    assert.ok((await panel(page, "top").getByRole("alert").textContent()).includes("No se pudieron"));
    await shot(page, "choose-failed");
    await calmly(page);
    await again.click(); // still down
    await again.waitFor();
    works = true;
    await calmly(page);
    await again.click();
    await option(page, "top", "English").waitFor();
    assert.equal(await focused(page), "English");

    // A known pair needs no list, and can talk.
    const known = await open({...small, prepare: (page) => page.route("**/api/languages", (route) => route.abort())});
    await known.waitForLoadState("networkidle");
    assert.equal(await known.locator(".choice:visible").count(), 0);
    assert.equal(await known.locator(".talk:visible").count(), 2);
    await name(known, "top").click();
    await option(known, "top", "Intentar de nuevo").waitFor();
    await calmly(known);
    await option(known, "top", "Volver").click();
    assert.equal(await known.locator(".talk:visible").count(), 2);
  },

  async "the list is slow: the screen is not empty"({open, shot}) {
    let go;
    const ready = new Promise((done) => { go = done; });
    const page = await open({...small, pair: null, locale: "en-US", prepare: (page) => page.route("**/api/languages", async (route) => { await ready; await route.fallback(); })});
    assert.equal(await panel(page, "top").getAttribute("aria-busy"), "true");
    assert.equal(await words(page, "bottom"), "The other person chooses their language");
    await shot(page, "choose-waiting");
    go();
    await listed(page, "top").first().waitFor();
    assert.equal(await panel(page, "top").getAttribute("aria-busy"), "false");
  },
};

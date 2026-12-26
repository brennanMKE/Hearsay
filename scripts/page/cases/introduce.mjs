// The introduction for somebody who is handed the phone (0031).

import assert from "node:assert/strict";
import {languages as written, say as text} from "../../../web/strings.js";
import {prompt} from "../prompt.mjs";
import {said} from "../said.mjs";
import {silence} from "../standins.mjs";
import {checkLayout} from "./screen.mjs";

const small = {width: 320, height: 568};
const phones = {small, usual: {width: 390, height: 844}, sideways: {width: 844, height: 390}, "small sideways": {width: 568, height: 320}};

const wave = (page) => page.locator(".wave");
const list = (page) => page.locator(".introduction");
const talk = (page, side) => page.locator(`.half[data-side=${side}] .talk`);
const words = (page) => page.locator(".half[data-side=top] .words");
const asked = (servers) => servers.requests.filter(({name, path}) => name === "mouthpiece" && path !== "/v1/info").map(({json}) => json);
const until = async (done, what) => {
  for (let i = 0; i < 600; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};
const local = (language) => ["translates", "notSaved", "mistakes", "computerVoice"].map((message) => text(language, message));
const answered = (page) => page.waitForFunction(async () => (await import("/offers.js")).translatedBy() !== undefined);
const calmly = (page) => page.waitForTimeout(450); // longer than a second tap by accident
const sound = (seconds) => ({status: 200, type: "audio/wav", body: silence(seconds)});

/** Runs in the page first. No microphone answers, and heard counts the sounds, without the silence of a tap. */
function watch() {
  globalThis.heard = 0;
  globalThis.elements = new Set();
  MediaDevices.prototype.getUserMedia = () => new Promise(() => {});
  const play = HTMLMediaElement.prototype.play;
  HTMLMediaElement.prototype.play = function () {
    elements.add(this);
    this.onplaying = () => { if (this.duration > .11) heard++; };
    return play.call(this);
  };
}
const heard = (page) => page.evaluate(() => globalThis.heard);
const sounds = (page) => page.evaluate(() => [...elements].some((e) => !e.paused && e.duration > .11));
const starts = (page, count = 1) => until(async () => await heard(page) >= count && await sounds(page), "the voice");

/** The server's answer, with other voices or another word for who translates. */
const offers = (more, voices = ["female"]) => (page) => page.route("**/api/languages", (route) => route.fulfill({
  json: {languages: written.map((code) => ({code, voices})), voices_known: true, hosted: "none", ...more},
}));

const cases = {
  async "introduction: one tap says the notice in the top half's language, once"({open, servers, shot}) {
    servers.mouthpiece = ({path}) => (path === "/v1/info" ? {status: 200, type: "application/json", body: JSON.stringify({language_voices: servers.voices, formats: ["wav"]})} : sound(.4));
    const page = await open({pair: {top: "ar", bottom: "en"}, before: watch});
    await answered(page);
    await page.waitForTimeout(300);
    assert.deepEqual(asked(servers), [], "it speaks by itself");
    assert.equal(await list(page).isVisible(), false);
    assert.equal(await wave(page).count(), 1);
    await shot(page, "introduction-before");
    await page.getByRole("button", {name: text("en", "introduce")}).click();
    await starts(page);
    assert.deepEqual(await list(page).locator("li").allTextContents(), local("ar"));
    assert.equal(await words(page).isVisible(), false);
    assert.equal(await wave(page).getAttribute("aria-label"), text("en", "finish"));
    await shot(page, "introduction-speaking");
    await until(async () => await heard(page) === 4, "the last sentence");
    await until(async () => !await list(page).isVisible(), "the end");
    assert.deepEqual(asked(servers).map(({text, language}) => [text, language]), local("ar").map((text) => [text, "ar"]));
    assert.equal(await words(page).textContent(), prompt("ar"));

    // Again, from memory, also after a conversation.
    await page.evaluate(async () => (await import("/app.js")).conversation.empty());
    await wave(page).click();
    await until(async () => await heard(page) === 8, "all of it again");
    assert.equal(asked(servers).length, 4, "it asked for the sound again");
    assert.equal(await page.evaluate(() => elements.size), 1, "it used more than one audio element");
  },

  async "introduction: what ends it, and nothing more is said"({open, servers, say}) {
    const page = await open({before: watch, prepare: offers()});
    await answered(page);
    servers.mouthpiece = () => sound(3);
    let count = 0;
    const ways = {
      "the top talk button": async () => { await talk(page, "top").click(); },
      "the bottom talk button": async () => { await talk(page, "bottom").click(); },
      "a second tap": async () => { await calmly(page); await wave(page).click(); },
      "the notice": async () => { await page.locator(".about").click(); await calmly(page); await page.locator(".accept").click(); },
      "an emptied conversation": () => page.evaluate(async () => (await import("/app.js")).conversation.empty()),
      "a hidden page": () => page.evaluate(() => {
        Object.defineProperty(document, "hidden", {value: true, configurable: true});
        document.dispatchEvent(new Event("visibilitychange"));
        delete document.hidden;
      }),
      "a turn": async () => { await say(page, "top", said.es.short, said.en.short); },
    };
    for (const [way, end] of Object.entries(ways)) {
      await wave(page).click();
      await starts(page, ++count);
      await end();
      assert.equal(await sounds(page), false, `${way} did not stop it`);
      assert.equal(await list(page).isVisible(), false, way);
      if (/talk button/.test(way)) {
        assert.equal(await wave(page).isVisible(), false, "it is in the way while somebody talks");
        await talk(page, way.split(" ")[1]).click(); // changed their mind
      }
      if (way !== "a turn") assert.equal(await wave(page).isVisible(), true, way);
    }
    await page.waitForTimeout(300);
    assert.equal(await heard(page), count, "it went on");
    // Not in the way during a conversation, and back for the next person.
    assert.equal(await wave(page).isVisible(), false);
    await page.locator(".clear").click();
    assert.equal(await wave(page).isVisible(), true);
    assert.equal(await list(page).isVisible(), false);
  },

  async "introduction: a talk button also stops a voice that is still on its way"({open}) {
    const page = await open({before: watch, prepare: offers()});
    await answered(page);
    let held;
    await page.route("**/api/speak", (route) => { held = route; });
    await wave(page).click();
    await until(() => held, "the question");
    await talk(page, "bottom").click();
    await held.fulfill({contentType: "audio/wav", body: silence(1)}).catch(() => {});
    await page.waitForTimeout(200);
    assert.equal(await heard(page), 0);
    assert.equal(await list(page).isVisible(), false);
  },

  async "introduction: without a voice, or if it fails, the sentences stay to be read"({open, servers, allow, shot}) {
    allow(/status of 503/);
    const page = await open({before: watch, prepare: offers({}, [])});
    await answered(page);
    await wave(page).click();
    await page.waitForTimeout(200);
    assert.deepEqual(await list(page).locator("li").allTextContents(), local("es"));
    assert.equal(await list(page).isVisible(), true);
    assert.equal(await wave(page).getAttribute("data-speaking"), null);
    assert.deepEqual(asked(servers), [], "it asked for a voice that is not there");
    await shot(page, "introduction-without-voice");
    await calmly(page);
    await wave(page).click();
    assert.equal(await list(page).isVisible(), false);

    const failing = await open({before: watch, prepare: offers()});
    await answered(failing);
    await failing.route("**/api/speak", (route) => route.fulfill({status: 503, json: {error: {code: "down"}}}));
    await wave(failing).click();
    await until(async () => await wave(failing).getAttribute("data-speaking") === null, "the failure");
    assert.equal(await list(failing).isVisible(), true);
    await talk(failing, "top").click();
    assert.equal(await list(failing).isVisible(), false);
    await talk(failing, "top").click();
    assert.equal(await list(failing).isVisible(), false, "the sentences came back by themselves");
  },

  async "introduction: it says who gets the words, and follows the language"({open}) {
    const page = await open({before: watch, prepare: offers({hosted: "anthropic"})});
    await answered(page);
    const texts = [];
    await page.route("**/api/speak", (route) => { texts.push(route.request().postDataJSON()); return route.fulfill({contentType: "audio/wav", body: silence(.2)}); });
    for (const language of ["es", "ar"]) {
      await page.evaluate(async (top) => (await import("/app.js")).conversation.setLanguages({top, bottom: "en"}), language);
      texts.length = 0;
      await wave(page).click();
      await until(() => texts.length === 5, "all five");
      assert.deepEqual(texts, ["translates", "notSaved", "sentToAnthropic", "mistakes", "computerVoice"].map((message) => ({text: text(language, message), language})));
    }
  },

  async "introduction: with a keyboard"({open}) {
    const page = await open({before: watch, prepare: offers({}, [])});
    await answered(page);
    await wave(page).focus();
    await page.keyboard.press("Enter");
    assert.equal(await list(page).isVisible(), true);
    await page.keyboard.press("Enter");
    assert.equal(await list(page).isVisible(), false);
    assert.equal(await wave(page).evaluate((e) => e === document.activeElement), true);
    await page.evaluate(async () => (await import("/app.js")).conversation.add("top", "…"));
    assert.equal(await talk(page, "top").evaluate((e) => e === document.activeElement), true, "a keyboard lost its place");
  },
};

for (const [name, viewport] of Object.entries(phones)) {
  cases[`introduction: it fits a ${name} phone, both ways up, with the largest text`] = async ({open, shot}) => {
    for (const top of ["ar", "es"]) {
      const page = await open({...viewport, pair: {top, bottom: "en"}, before: watch, prepare: offers({hosted: "anthropic"})});
      await answered(page);
      await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(.5)}));
      for (const larger of [false, true]) {
        if (larger) {
          await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
          for (let i = 0; i < 2; i++) await page.locator(".half[data-side=top] .size").click();
          await page.locator(".turn").click();
        }
        // There a long name touches the talk button, with or without a wave.
        const tight = larger && name === "small sideways";
        const file = `introduction-${name.replace(" ", "-")}-${top}${larger ? "-largest-turned" : ""}`;
        if (!tight) await checkLayout(page);
        await checkWave(page);
        await shot(page, `${file}-before`);
        const from = await heard(page); // before the tap, or the first may already count
        await wave(page).click();
        for (const i of [1, 2, 3, 4, 5]) {
          let seen; // in the moment that it is spoken
          await until(async () => (seen = await inSight(page, i - 1, from + i)) !== undefined, `sentence ${i}`);
          assert.ok(seen, `sentence ${i} is spoken out of sight, ${file}`);
          if (i === 2) {
            await checkWave(page);
            if (!tight) await checkLayout(page);
            await shot(page, file);
          }
        }
        await until(async () => !await list(page).isVisible(), "the end");
      }
      await page.context().close();
    }
  };
}

export default cases;

/** The wave is on the screen, can be tapped, and covers nothing. */
async function checkWave(page) {
  const {box, others, width, height, cut} = await page.evaluate(() => {
    const box = (e) => e.getBoundingClientRect().toJSON();
    const list = document.querySelector(".introduction");
    return {
      box: box(document.querySelector(".wave")), width: innerWidth, height: innerHeight,
      others: ["talk", "name", "size", "speech"].map((name) => ({name, ...box(document.querySelector(`.half[data-side=top] .${name}`))})),
      cut: list.scrollWidth > list.clientWidth,
    };
  });
  assert.ok(box.left >= 0 && box.top >= 0 && box.right <= width && box.bottom <= height, "the wave is off the screen");
  assert.ok(box.width >= 44 && box.height >= 44);
  for (const other of others) assert.ok(box.right <= other.left + .5 || other.right <= box.left + .5 || box.bottom <= other.top + .5 || other.bottom <= box.top + .5, `the wave covers ${other.name}`);
  assert.equal(cut, false, "a sentence is too wide");
}

/**
 * Whether a sentence can be read, or at least its first line if it is too tall.
 * Undefined unless it is the one that is spoken now.
 */
const inSight = (page, i, count) => page.evaluate(({i, count}) => {
  if (globalThis.heard !== count) return undefined;
  const list = document.querySelector(".introduction"), item = list.children[i];
  const top = item.offsetTop - list.scrollTop;
  return top >= -1 && (top + item.offsetHeight <= list.clientHeight + 1 || top <= 1);
}, {i, count});

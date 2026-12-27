// The two spoken guides: for somebody who is handed the phone (0031), and for
// whoever uses it (0049).

import assert from "node:assert/strict";
import {languages as written, say as text} from "../../../web/strings.js";
import {prompt} from "../prompt.mjs";
import {said} from "../said.mjs";
import {silence} from "../standins.mjs";
import {checkLayout} from "./screen.mjs";

const small = {width: 320, height: 568};
const phones = {small, usual: {width: 390, height: 844}, sideways: {width: 844, height: 390}, "small sideways": {width: 568, height: 320}};

const other = (page) => page.locator(".half[data-side=top] .guide");
const list = (page, side = "top") => page.locator(`.half[data-side=${side}] .introduction`);
const guide = (page) => page.locator(".half[data-side=bottom] .guide");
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
const talking = ["howTap", "howShort", "howClear", "howFinish", "howWait", "howAnswer"];
const introduced = (...sent) => ["translates", "notSaved", ...sent, ...talking, "mistakes", "computerVoice"];
const local = (language) => introduced().map((message) => text(language, message));
const owners = (language) => ["translates", ...talking, "howCheck", "howOther", "howAgain"].map((message) => text(language, message));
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
  async "introduction: one tap says the notice and how to talk in the top half's language, once"({open, servers, shot}) {
    servers.mouthpiece = ({path}) => (path === "/v1/info" ? {status: 200, type: "application/json", body: JSON.stringify({language_voices: servers.voices, formats: ["wav"]})} : sound(.3));
    const page = await open({pair: {top: "ar", bottom: "en"}, before: watch});
    await answered(page);
    await page.waitForTimeout(300);
    assert.deepEqual(asked(servers), [], "it speaks by itself");
    assert.equal(await list(page).isVisible(), false);
    assert.equal(await other(page).count(), 1);
    await shot(page, "introduction-before");
    await page.getByRole("button", {name: text("en", "introduce")}).click();
    await starts(page);
    assert.deepEqual(await list(page).locator("li").allTextContents(), local("ar"));
    assert.equal(await words(page).isVisible(), false);
    assert.equal(await other(page).getAttribute("aria-label"), text("en", "finish"));
    await shot(page, "introduction-speaking");
    await until(async () => await heard(page) === 10, "the last sentence");
    await until(async () => !await list(page).isVisible(), "the end");
    assert.deepEqual(asked(servers).map(({text, language}) => [text, language]), local("ar").map((text) => [text, "ar"]));
    assert.equal(await words(page).textContent(), prompt("ar"));

    // Again, from memory, also after a conversation.
    await page.evaluate(async () => (await import("/app.js")).conversation.empty());
    await other(page).click();
    await until(async () => await heard(page) === 20, "all of it again");
    assert.equal(asked(servers).length, 10, "it asked for the sound again");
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
      "a second tap": async () => { await calmly(page); await other(page).click(); },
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
      await other(page).click();
      await starts(page, ++count);
      await end();
      assert.equal(await sounds(page), false, `${way} did not stop it`);
      assert.equal(await list(page).isVisible(), false, way);
      if (/talk button/.test(way)) {
        assert.equal(await other(page).isVisible(), false, "it is in the way while somebody talks");
        await talk(page, way.split(" ")[1]).click(); // changed their mind
      }
      if (way !== "a turn") assert.equal(await other(page).isVisible(), true, way);
    }
    await page.waitForTimeout(300);
    assert.equal(await heard(page), count, "it went on");
    // Not in the way during a conversation, and back for the next person.
    assert.equal(await other(page).isVisible(), false);
    await page.locator(".clear").click();
    assert.equal(await other(page).isVisible(), true);
    assert.equal(await list(page).isVisible(), false);
  },

  async "introduction: a talk button also stops a voice that is still on its way"({open}) {
    const page = await open({before: watch, prepare: offers()});
    await answered(page);
    let held;
    await page.route("**/api/speak", (route) => { held = route; });
    await other(page).click();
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
    await other(page).click();
    await page.waitForTimeout(200);
    assert.deepEqual(await list(page).locator("li").allTextContents(), local("es"));
    assert.equal(await list(page).isVisible(), true);
    assert.equal(await other(page).getAttribute("data-speaking"), null);
    assert.deepEqual(asked(servers), [], "it asked for a voice that is not there");
    await shot(page, "introduction-without-voice");
    await calmly(page);
    await other(page).click();
    assert.equal(await list(page).isVisible(), false);

    const failing = await open({before: watch, prepare: offers()});
    await answered(failing);
    await failing.route("**/api/speak", (route) => route.fulfill({status: 503, json: {error: {code: "down"}}}));
    await other(failing).click();
    await until(async () => await other(failing).getAttribute("data-speaking") === null, "the failure");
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
      await other(page).click();
      await until(() => texts.length === 11, "all of them");
      assert.deepEqual(texts, introduced("sentToAnthropic").map((message) => ({text: text(language, message), language})));
    }
  },

  async "introduction: with a keyboard"({open}) {
    const page = await open({before: watch, prepare: offers({}, [])});
    await answered(page);
    await other(page).focus();
    await page.keyboard.press("Enter");
    assert.equal(await list(page).isVisible(), true);
    await page.keyboard.press("Enter");
    assert.equal(await list(page).isVisible(), false);
    assert.equal(await other(page).evaluate((e) => e === document.activeElement), true);
    await page.evaluate(async () => (await import("/app.js")).conversation.add("top", "…"));
    assert.equal(await talk(page, "top").evaluate((e) => e === document.activeElement), true, "a keyboard lost its place");
  },
};

for (const [name, viewport] of Object.entries(phones)) {
  for (const top of ["ar", "es"]) {
    cases[`introduction: it fits a ${name} phone, both ways up, with the largest text, ${top}`] = async ({open, shot}) => {
      const page = await open({...viewport, pair: {top, bottom: "en"}, before: watch, prepare: offers({hosted: "anthropic"})});
      await answered(page);
      await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(.4)}));
      for (const larger of [false, true]) {
        if (larger) {
          await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
          for (let i = 0; i < 2; i++) await page.locator(".half[data-side=top] .size").click();
          await page.locator(".turn").click();
        }
        // There a long name touches the talk button, with or without a button.
        const tight = larger && name === "small sideways";
        const file = `introduction-${name.replace(" ", "-")}-${top}${larger ? "-largest-turned" : ""}`;
        if (!tight) await checkLayout(page);
        await checkButton(page);
        await shot(page, `${file}-before`);
        const from = await heard(page); // before the tap, or the first may already count
        await other(page).click();
        for (let i = 1; i <= 11; i++) {
          let seen; // in the moment that it is spoken
          await until(async () => (seen = await inSight(page, i - 1, from + i)) !== undefined, `sentence ${i}`);
          assert.ok(seen, `sentence ${i} is spoken out of sight, ${file}`);
          if (i === 2) {
            await checkButton(page);
            if (!tight) await checkLayout(page);
            await shot(page, file);
          }
        }
        await until(async () => !await list(page).isVisible(), "the end");
      }
    };
  }
}

Object.assign(cases, {
  async "guide: it comes once, after the first notice, in the owner's language"({open, servers, shot}) {
    servers.mouthpiece = ({path}) => (path === "/v1/info" ? {status: 200, type: "application/json", body: JSON.stringify({language_voices: servers.voices, formats: ["wav"]})} : sound(.3));
    const page = await open({width: 320, height: 568, pair: {top: "ar", bottom: "es"}, before: watch, notice: true, locale: "es-MX"});
    await page.locator(".accept").waitFor();
    assert.deepEqual(asked(servers), [], "it speaks before the notice is accepted");
    await calmly(page);
    await page.locator(".accept").click();
    await starts(page);
    assert.deepEqual(await list(page, "bottom").locator("li").allTextContents(), owners("es"));
    assert.equal(await page.locator(".half[data-side=bottom]").getAttribute("data-step"), "translates");
    await shot(page, "guide-first");
    await until(async () => await heard(page) === 10, "the last sentence");
    await until(async () => !await list(page, "bottom").isVisible(), "the end");
    assert.deepEqual(asked(servers).map(({text, language}) => [text, language]), owners("es").map((text) => [text, "es"]));
    assert.equal(await page.locator("[data-step]").count(), 0, "a button still stands out");

    // Not by itself again, also if somebody opens the notice, but with a tap.
    await page.locator(".about").click();
    await calmly(page);
    await page.locator(".accept").click();
    await page.waitForTimeout(200);
    assert.equal(await heard(page), 10);
    await page.reload();
    await answered(page);
    assert.equal(await guide(page).getAttribute("data-new"), null);
    await guide(page).click();
    await starts(page);
  },

  async "guide: a phone from before it was there shows that it is new, and stays quiet"({open, servers, shot}) {
    const page = await open({before: watch, prepare: offers()});
    await answered(page);
    servers.mouthpiece = () => sound(3);
    await page.waitForTimeout(200);
    assert.deepEqual([await heard(page), await guide(page).getAttribute("data-new")], [0, ""]);
    await shot(page, "guide-new");
    await page.getByRole("button", {name: text("en", "guide")}).click();
    await starts(page);
    assert.equal(await guide(page).getAttribute("data-new"), null);

    // One guide at a time.
    await other(page).click();
    await starts(page, 2);
    assert.deepEqual([await list(page).isVisible(), await list(page, "bottom").isVisible()], [true, false]);
    await calmly(page);
    await guide(page).click();
    await starts(page, 3);
    assert.deepEqual([await list(page).isVisible(), await list(page, "bottom").isVisible()], [false, true]);
    await talk(page, "bottom").click();
    assert.deepEqual([await sounds(page), await list(page, "bottom").isVisible(), await guide(page).isVisible()], [false, false, false]);
  },

  async "guide: the owner may have the top half"({open, servers, shot}) {
    const page = await open({pair: {top: "en", bottom: "ar"}, before: watch, notice: true, prepare: offers()});
    servers.mouthpiece = () => sound(3);
    await page.locator(".accept").waitFor();
    await answered(page);
    await calmly(page);
    assert.equal(await other(page).getAttribute("data-new"), "");
    assert.equal(await guide(page).getAttribute("data-new"), null);
    await page.locator(".accept").click();
    await starts(page);
    assert.deepEqual(await list(page).locator("li").allTextContents(), owners("en"));
    assert.equal(await list(page, "bottom").isVisible(), false);
    await shot(page, "guide-owner-on-top");
    await guide(page).click();
    await starts(page, 2);
    assert.deepEqual(await list(page, "bottom").locator("li").allTextContents(), local("ar"));
    assert.equal(await other(page).getAttribute("data-new"), null);
  },

  async "guide: it is in the main language if neither person has that"({open}) {
    const page = await open({before: watch, prepare: offers({}, [])});
    await answered(page);
    await page.evaluate(async () => (await import("/app.js")).conversation.setMain("ko"));
    await guide(page).click();
    assert.deepEqual(await list(page, "bottom").locator("li").allTextContents(), owners("ko"));
    assert.equal(await list(page, "bottom").getAttribute("lang"), "ko");
  },

  async "guide: both can be read in every language, on a small phone"({open, shot}) {
    for (const larger of [false, true]) {
      const page = await open({...small, before: watch, prepare: offers({hosted: "anthropic"}, [])});
      await answered(page);
      if (larger) await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
      for (const [i, bottom] of written.entries()) {
        const top = written[(i + 1) % written.length];
        await page.evaluate(async ({top, bottom}) => {
          const {conversation} = await import("/app.js");
          conversation.setLanguages({top, bottom});
          conversation.setMain(bottom);
        }, {top, bottom});
        await other(page).click();
        await guide(page).click();
        for (const side of ["top", "bottom"]) {
          assert.equal(await list(page, side).isVisible(), true);
          const {wide, last} = await list(page, side).evaluate((e) => {
            e.scrollTop = e.scrollHeight;
            const at = e.lastElementChild.getBoundingClientRect(), box = e.getBoundingClientRect();
            return {wide: e.scrollWidth > e.clientWidth || [...e.querySelectorAll("span")].some((s) => s.scrollWidth > s.clientWidth + 1), last: at.bottom <= box.bottom + 1};
          });
          assert.deepEqual({wide, last}, {wide: false, last: true}, `${side} ${top}-${bottom}, larger: ${larger}`);
          await list(page, side).evaluate((e) => { e.scrollTop = 0; });
        }
        if (["de", "ar"].includes(bottom)) await shot(page, `guide-both-${bottom}${larger ? "-larger" : ""}`);
      }
      await page.context().close();
    }
  },
});

for (const [name, viewport] of Object.entries(phones)) {
  cases[`guide: each sentence is in sight while it is spoken, ${name} phone`] = async ({open, shot}) => {
    const page = await open({...viewport, before: watch, prepare: offers()});
    await answered(page);
    await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(.4)}));
    await checkLayout(page);
    await guide(page).click();
    for (let i = 1; i <= 10; i++) {
      let seen;
      await until(async () => (seen = await inSight(page, i - 1, i, "bottom")) !== undefined, `sentence ${i}`);
      assert.ok(seen, `sentence ${i} is spoken out of sight`);
      assert.equal(await other(page).evaluate((e) => getComputedStyle(e).boxShadow !== "none"), i === 9, `the other button, sentence ${i}`);
      if (i === 2) await checkLayout(page);
      if (i === 1 || i === 9) await shot(page, `guide-${name.replace(" ", "-")}-${i}`);
    }
  };
}

export default cases;

/** The button is on the screen, can be tapped, and covers nothing. */
async function checkButton(page) {
  const {box, others, width, height, cut} = await page.evaluate(() => {
    const box = (e) => e.getBoundingClientRect().toJSON();
    const list = document.querySelector(".half[data-side=top] .introduction");
    return {
      box: box(document.querySelector(".half[data-side=top] .guide")), width: innerWidth, height: innerHeight,
      others: ["talk", "name", "size", "speech"].map((name) => ({name, ...box(document.querySelector(`.half[data-side=top] .${name}`))})),
      cut: list.scrollWidth > list.clientWidth,
    };
  });
  assert.ok(box.left >= 0 && box.top >= 0 && box.right <= width && box.bottom <= height, "the button is off the screen");
  assert.ok(box.width >= 44 && box.height >= 44);
  for (const other of others) assert.ok(box.right <= other.left + .5 || other.right <= box.left + .5 || box.bottom <= other.top + .5 || other.bottom <= box.top + .5, `the button covers ${other.name}`);
  assert.equal(cut, false, "a sentence is too wide");
}

/**
 * Whether a sentence can be read, or at least its first line if it is too tall.
 * Undefined unless it is the one that is spoken now.
 */
const inSight = (page, i, count, side = "top") => page.evaluate(({i, count, side}) => {
  if (globalThis.heard !== count) return undefined;
  const list = document.querySelector(`.half[data-side=${side}] .introduction`), item = list.children[i];
  const top = item.offsetTop - list.scrollTop;
  return top >= -1 && (top + item.offsetHeight <= list.clientHeight + 1 || top <= 1);
}, {i, count, side});

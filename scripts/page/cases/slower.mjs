// Every second replay in a row is slower (0027).

import assert from "node:assert/strict";
import {said} from "../said.mjs";
import {silence} from "../standins.mjs";
import {checkLayout} from "./screen.mjs";

const again = (page, side) => page.locator(`.half[data-side=${side}] .again`);
const talk = (page, side) => page.locator(`.half[data-side=${side}] .talk`);
const snail = (page, side) => again(page, side).locator(".slow");
const state = (page, side) => page.evaluate(async (side) => (await import("/app.js")).interpreting.of(side), side);
const until = async (done, what) => {
  for (let i = 0; i < 600; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};
const isOver = (page, side) => until(async () => (await state(page, side)).state === "idle", "the end of the voice");

/** Runs in the page first. The speed of every sound but the silence of a tap. */
function watchRates() {
  globalThis.rates = [];
  const play = HTMLMediaElement.prototype.play;
  HTMLMediaElement.prototype.play = function () {
    if (globalThis.refusing) return Promise.reject(new DOMException("tap first", "NotAllowedError"));
    globalThis.element = this;
    this.onplaying = () => { if (this.duration > .11) rates.push(this.playbackRate); };
    return play.call(this);
  };
}
const rates = (page) => page.evaluate(() => globalThis.rates);

/** As if somebody had just said it. */
const finish = (page, side, text) => page.evaluate(async ({side, text}) => {
  const {conversation, interpreting} = await import("/app.js");
  interpreting.start({id: conversation.add(side, text), side, text, ended: "tap"});
}, {side, text});

const hertz = 440;
/** A WAV with an even tone, like that of silence(). */
function tone(seconds) {
  const wav = silence(seconds);
  for (let i = 0; 44 + 2 * i < wav.length; i++) wav.writeInt16LE(Math.round(12000 * Math.sin(2 * Math.PI * hertz * i / 24000)), 44 + 2 * i);
  return wav;
}
const sound = (body) => ({status: 200, type: "audio/wav", body});

export default {
  async "slower: every second replay in a row, with a snail before it"({open, servers, shot}) {
    servers.mouthpiece = () => sound(silence(.4));
    const page = await open({before: watchRates});
    await finish(page, "top", said.es.short);
    await until(async () => (await rates(page)).length === 1, "the voice");
    for (const [slower, count] of [[false, 2], [true, 3], [false, 4], [true, 5]]) {
      await isOver(page, "bottom");
      assert.equal(await snail(page, "bottom").isVisible(), slower);
      assert.equal(await again(page, "bottom").getAttribute("aria-label"), slower ? "Hear it again, slower" : "Hear it again");
      if (count < 4) await shot(page, slower ? "slower-next" : "slower-not-next");
      await again(page, "bottom").click();
      await until(async () => (await rates(page)).length === count, "the replay");
    }
    assert.deepEqual(await rates(page), [1, 1, .8, 1, .8]);
    await isOver(page, "bottom");

    // Another sentence starts from the beginning.
    await again(page, "bottom").click();
    await isOver(page, "bottom");
    assert.equal(await snail(page, "bottom").isVisible(), true);
    await finish(page, "top", said.es.more);
    await until(async () => (await rates(page)).length === 7, "the next sentence");
    assert.equal((await rates(page)).at(-1), 1);
    assert.equal(await snail(page, "bottom").isVisible(), false);
  },

  async "slower: a tap to talk starts the row again"({open, servers}) {
    servers.mouthpiece = () => sound(silence(.3));
    const page = await open({before: watchRates, prepare: (page) => page.addInitScript(() => {
      MediaDevices.prototype.getUserMedia = () => new Promise(() => {}); // never answers
    })});
    await finish(page, "top", said.es.short);
    await until(async () => (await rates(page)).length === 1, "the voice");
    await isOver(page, "bottom");
    await again(page, "bottom").click();
    await isOver(page, "bottom");
    assert.equal((await state(page, "bottom")).slow, true);
    await talk(page, "bottom").click();
    await talk(page, "bottom").click(); // changed their mind
    assert.equal(await snail(page, "bottom").isVisible(), false);
    await again(page, "bottom").click();
    await until(async () => (await rates(page)).length === 3, "the replay");
    assert.deepEqual(await rates(page), [1, 1, 1]);
  },

  async "slower: a voice that was never heard is not a replay, and a refused slow one stays slow"({open, servers}) {
    servers.mouthpiece = () => sound(silence(.3));
    const page = await open({before: watchRates});
    const refuse = (on) => page.evaluate((on) => { globalThis.refusing = on; }, on);
    const refused = () => until(async () => (await state(page, "bottom")).voiceCode === "refused", "the refusal");
    const hear = async (count) => {
      await again(page, "bottom").click();
      await until(async () => (await rates(page)).length === count, `sound ${count}`);
      await isOver(page, "bottom");
    };
    // The sound does not come, so nobody heard anything yet.
    await page.route("**/api/speak", (route) => route.fulfill({json: {error: {code: "busy"}}}));
    await finish(page, "top", said.es.short);
    await until(async () => (await state(page, "bottom")).voiceCode, "the failure");
    await page.unrouteAll();
    await hear(1);
    assert.equal(await snail(page, "bottom").isVisible(), false, "the first time was no replay");
    await hear(2);
    assert.equal(await snail(page, "bottom").isVisible(), true);
    await refuse(true);
    await again(page, "bottom").click();
    await refused();
    assert.equal(await snail(page, "bottom").isVisible(), true);
    await refuse(false);
    await hear(3);
    assert.deepEqual(await rates(page), [1, 1, .8]);
    assert.equal(await snail(page, "bottom").isVisible(), false);
  },

  async "slower: it takes longer, and is not deeper"({open, servers, browserName}) {
    servers.mouthpiece = () => sound(tone(2));
    const page = await open({before: watchRates});
    await finish(page, "top", said.es.short);
    await until(async () => (await rates(page)).length === 1, "the voice");
    assert.equal(await page.evaluate(() => element.preservesPitch ?? element.webkitPreservesPitch), true);
    await isOver(page, "bottom");
    if (browserName !== "chromium") return; // the sound is muted there, so it can't be measured
    await page.locator(".again:visible").click(); // and now sound may be measured, too
    await page.evaluate(() => {
      const context = new AudioContext();
      globalThis.meter = context.createAnalyser();
      meter.fftSize = 16384;
      context.createMediaElementSource(element).connect(meter); // to nowhere else
    });
    await isOver(page, "bottom");
    await again(page, "bottom").click();
    await until(async () => (await rates(page)).length === 3, "the slower one");
    await page.waitForTimeout(1000);
    const {heard, rate} = await page.evaluate(() => {
      const bins = new Float32Array(meter.frequencyBinCount);
      meter.getFloatFrequencyData(bins);
      const loudest = bins.indexOf(Math.max(...bins));
      return {heard: loudest * meter.context.sampleRate / meter.fftSize, rate: element.playbackRate};
    });
    assert.equal(rate, .8);
    assert.ok(Math.abs(heard - hertz) < 8, `the tone of ${hertz} Hz became ${heard}`); // 352 if it were deeper
  },

  async "slower: the snail has room on the smallest phone, also turned and with large text"({open, servers, shot}) {
    servers.mouthpiece = () => sound(silence(.2));
    for (const [name, viewport] of Object.entries({small: {width: 320, height: 568}, sideways: {width: 568, height: 320}})) {
      const page = await open({...viewport, pair: {top: "ar", bottom: "en"}, before: watchRates});
      await page.route("**/api/translate", async (route) => {
        const answer = await (await route.fetch()).json();
        return route.fulfill({json: {...answer, reasoned: true}}); // so that the warning is there too
      });
      await page.evaluate(() => { document.documentElement.style.fontSize = "32px"; });
      await page.locator(".turn").click();
      for (const [from, to, text] of [["top", "bottom", said.ar.short], ["bottom", "top", said.en.answer]]) {
        await finish(page, from, text);
        await until(async () => (await state(page, to)).voice === "ready", "the voice");
        await isOver(page, to);
        await again(page, to).click();
        await isOver(page, to);
        assert.equal(await snail(page, to).isVisible(), true);
        await checkLayout(page);
        const {left, right, top, bottom} = await snail(page, to).evaluate((e) => e.getBoundingClientRect().toJSON());
        assert.ok(left >= 0 && top >= 0 && right <= viewport.width && bottom <= viewport.height, "the snail is off the screen");
        await shot(page, `slower-${name}-${to}`);
      }
      await page.context().close();
    }
  },
};

// A whole conversation on one page (0023), as two people have it: from the
// notice to the empty screen, with recorded clips, the real server and the
// stand-ins. Arabic is on the top half, so one side is right to left. The
// runner then checks the storage, the logs and the console.

import assert from "node:assert/strict";
import {direction, say as text} from "../../../web/strings.js";
import {prompt} from "../prompt.mjs";
import {said} from "../said.mjs";
import {silence} from "../standins.mjs";

const until = async (done, what) => {
  for (let i = 0; i < 600; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};

const cases = {
  async "a whole conversation: both ways, right to left, a failure, the voice, ✗ and clear"({open, servers, allow, shot}) {
    allow(/status of 502/);
    const page = await open({width: 320, height: 568, pair: {top: "ar", bottom: "en"}, hears: [.5, "speech", 20], notice: true});
    const half = (side) => page.locator(`.half[data-side=${side}]`);
    const button = (side, message) => half(side).getByRole("button", {name: text("en", message), exact: true});
    const words = (side) => half(side).locator(".words").textContent();
    const shows = (top, bottom) => until(async () => await words("top") === top && await words("bottom") === bottom, `${top} and ${bottom}`);
    const voiceIs = (state) => until(() => page.evaluate(async (state) => {
      const {interpreting} = await import("/app.js");
      return ["top", "bottom"].some((side) => interpreting.of(side).state === "speaking") === (state === "on");
    }, state), `the voice to be ${state}`);
    let guided = 0; // sentences of the guide
    const spoken = () => servers.requests.filter(({name, path}) => name === "mouthpiece" && path !== "/v1/info").map(({json}) => [json.language, json.text]).slice(guided);
    const usual = servers.mouthpiece;
    servers.mouthpiece = (request) => (request.path === "/v1/info" ? usual.call(servers, request) : {status: 200, type: "audio/wav", body: silence(3)});

    await page.locator(".accept").waitFor();
    await page.waitForTimeout(450); // longer than a second tap by accident
    await page.locator(".accept").click();
    await half("bottom").locator(".introduction").waitFor(); // on the first visit
    await until(() => spoken().length, "the guide");
    for (const [side, language] of [["top", "ar"], ["bottom", "en"]]) {
      assert.deepEqual([await half(side).locator(".words").getAttribute("lang"), await half(side).locator(".words").getAttribute("dir")], [language, direction(language)]);
    }

    // Arabic asks, and the model first answers in the wrong language.
    const translator = servers.translator;
    servers.translator = () => ({status: 200, type: "application/json",
      body: JSON.stringify({choices: [{message: {content: said.ar.answer}, finish_reason: "stop"}]})});
    servers.hears = {text: said.ar.short, language: "ar"};
    await button("top", "speak").click();
    await until(async () => await words("top") === said.ar.short, "the question");
    // Somebody talks, so the guide is over, and nothing more of it is asked for.
    assert.equal(await half("bottom").locator(".introduction").isVisible(), false);
    const told = spoken();
    assert.deepEqual(told, ["translates", "howTap", "howShort", "howClear", "howFinish", "howWait", "howAnswer", "howCheck", "howOther", "howAgain"].slice(0, told.length).map((message) => ["en", text("en", message)]));
    guided = told.length;
    await button("top", "finish").click();
    await button("bottom", "retry").waitFor();
    assert.equal(await half("bottom").locator(".problem").getAttribute("data-message"), "notTranslated");
    await shot(page, "conversation-failed");
    servers.translator = translator;
    await button("bottom", "retry").click();
    await shows(said.ar.short, said.en.short);

    // The voice is stopped by the answer, in English.
    await voiceIs("on");
    servers.hears = {text: said.en.answer, language: "en"};
    await button("bottom", "speak").click();
    await voiceIs("off");
    await until(async () => await words("bottom") === said.en.answer, "the answer");
    await button("bottom", "finish").click();
    await shows(said.ar.answer, said.en.answer);
    await voiceIs("on");
    assert.deepEqual(servers.requests.filter(({name}) => name === "earshot").map(({language, loudest}) => [language, loudest > .1]), [["ar", true], ["en", true]]);
    assert.deepEqual(spoken(), [["en", said.en.short], ["ar", said.ar.answer]]);
    await shot(page, "conversation-answered");

    // Said again from memory, then crossed out, which also stops the voice.
    await voiceIs("off");
    await button("top", "hearAgain").click();
    await voiceIs("on");
    assert.equal(spoken().length, 2, "it asked for the sound again");
    await button("top", "crossOut").click();
    await voiceIs("off");
    for (const side of ["top", "bottom"]) assert.equal(await half(side).locator(".sentence[data-crossed]").count(), 1);
    await shot(page, "conversation-crossed-out");

    await page.locator(".clear").click();
    await shows(prompt("ar"), prompt("en"));
    assert.equal(await page.evaluate(async () => (await import("/app.js")).conversation.turns.length), 0);
  },
};
for (const run of Object.values(cases)) run.microphone = true;
export default cases;

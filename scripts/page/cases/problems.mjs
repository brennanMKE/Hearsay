// What people read when something goes wrong (0020): every code, how long it
// tries again by itself, and signing in during a conversation.

import assert from "node:assert/strict";
import {languages, say as text} from "../../../web/strings.js";
import {said} from "../said.mjs";
import {silence} from "../standins.mjs";

const half = (page, side) => page.locator(`.half[data-side=${side}]`);
const problem = (page, side) => half(page, side).locator(".problem");
const words = (page, side) => half(page, side).locator(".words");
const note = (page, side) => half(page, side).locator(".note");
const retry = (page, side) => problem(page, side).getByRole("button");
const until = async (done, what) => {
  for (let i = 0; i < 400; i++) {
    if (await done()) return;
    await new Promise((next) => setTimeout(next, 25));
  }
  assert.fail(`waited too long for ${what}`);
};
export const iPhone = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1";
export const android = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Mobile Safari/537.36";
/** The message of each half, or null: [top, bottom]. */
const shown = (page) => page.evaluate(() => ["top", "bottom"].map((side) => {
  const {hidden, dataset} = document.querySelector(`.half[data-side=${side}] .problem`);
  return hidden ? null : dataset.message;
}));
const says = (page, wanted) => until(async () => JSON.stringify(await shown(page)) === JSON.stringify(wanted), JSON.stringify(wanted));

/** As if somebody had just said it. */
const finish = (page, side, said) => page.evaluate(async ({side, said}) => {
  const {conversation, interpreting} = await import("/app.js");
  interpreting.start({id: conversation.add(side, said), side, text: said, ended: "tap"});
}, {side, said});
const refuse = (status, code, headers = {}) => ({status, headers, json: {error: {code}}});
const translated = {json: {outcome: "translated", translation: said.en.short, pieces: [said.en.short], missing_times: [], reasoned: false}};

/** Moves the page's time, with pauses for answers from the network. */
async function pass(page, seconds) {
  for (let left = seconds * 1000; left > 0; left -= 250) {
    await page.clock.runFor(Math.min(left, 250));
    await page.evaluate(() => new Promise((next) => { const {port1, port2} = new MessageChannel(); port1.onmessage = next; port2.postMessage(0); }));
    await new Promise((next) => setTimeout(next, 5));
  }
}

/** Takes the place of Earshot's capture.mjs: a microphone that hears speech when hear(seconds) is called. */
const madeUpMicrophone = (page) => page.route("**/earshot/capture.mjs", (route) => route.fulfill({contentType: "text/javascript", body: `
  export async function startCapture({onBlock}) {
    globalThis.hear = (seconds) => {
      for (let i = 0; i < seconds * 50; i++) onBlock(new Float32Array(320).map((_, n) => (i % 20 < 17 ? .3 : .0005) * Math.sin(n + 1)));
    };
    return {sampleRate: 16000, stop() {}};
  }`}));

const quietHalf = {state: "idle", code: null, id: null, canRetry: false, late: false};
const heard = (code, more = {}) => ({listening: {top: {state: "failed", code, canRetry: !/^(microphone|nothing)/.test(code), ...more}}});
const failed = (code) => ({interpreting: {state: "failed", code}});
const mute = (voiceCode) => ({interpreting: {state: "idle", voiceCode, voice: voiceCode === "no_voice" ? null : "wanted"}, translation: said.en.short});

// Arabic speaks in the top half, and English listens in the bottom half, which
// is the phone owner's. Each row: what happened, what the two halves say, and
// where there is a button or a link.
export const table = [
  ["nothing heard", heard("nothing_heard"), ["nothingHeard", null]],
  ["microphone refused", heard("microphone_refused"), ["theyFix", "refused"]],
  ["microphone unsupported", heard("microphone_unsupported"), ["theyFix", "otherBrowser"]],
  ...["missing", "busy", "failed", "lost"].map((why) => [`microphone ${why}`, heard(`microphone_${why}`), ["noMicrophone", null]]),
  ...[["busy", "busy"], ["limit", "busy"], ["down", "noListening"], ["slow", "noListening"], ["network", "noConnection"],
    ...["internal", "forbidden", "wrong_host", "unsupported_media", "bad_request", "not_found", "a_new_code", "constructor"].map((code) => [code, "unknown"]),
  ].map(([code, message]) => [`listening ${code}`, heard(code), [message, "moment"], "top"]),
  ["listening too_large", heard("too_large"), ["tooLong", null]],
  ["listening sign_in", heard("sign_in"), ["theyFix", "signInAgain"], "bottom"],
  ["listening not_allowed", heard("not_allowed"), ["theyFix", "notAllowed"], "bottom"],
  ["listening late", {listening: {top: {state: "finishing", late: true}}}, ["waiting", null]],
  ["listening down while they speak", heard("down", {state: "listening"}), ["keepSpeaking", null]],
  ["listening not_allowed while they speak", heard("not_allowed", {state: "listening"}), [null, null]],
  ["translating late", {interpreting: {state: "translating", late: true}, turn: true}, [null, "waiting"]],
  ...["wrong_language", "not_translated"].map((code) => [`translating ${code}`, {...failed(code), turn: true}, ["sayOtherwise", "notTranslated"], "bottom"]),
  ...[["busy", "busy"], ["limit", "busy"], ["down", "noTranslating"], ["slow", "noTranslating"], ["internal", "noTranslating"], ["a_new_code", "noTranslating"], ["network", "noConnection"],
  ].map(([code, message]) => [`translating ${code}`, {...failed(code), turn: true}, ["notYet", message], "bottom"]),
  ["translating too_large", {...failed("too_large"), turn: true}, ["tooLong", "notTranslated"]],
  ["translating sign_in", {...failed("sign_in"), turn: true}, ["theyFix", "signInAgain"], "bottom"],
  ["translating not_allowed", {...failed("not_allowed"), turn: true}, ["theyFix", "notAllowed"], "bottom"],
  ["voice none", mute("no_voice"), [null, "noVoice"]],
  ...["refused", "interrupted", "unplayable"].map((code) => [`voice ${code}`, mute(code), [null, "tapToHear"]]),
  ...["busy", "down", "slow", "network", "internal"].map((code) => [`voice ${code}`, mute(code), [null, "voiceDown"]]),
  ["voice sign_in", mute("sign_in"), ["theyFix", "signInAgain"], "bottom"],
];

/** Puts a state into the page, as its own modules would report it. */
export async function put(page, {listening = {}, interpreting, turn, translation}) {
  await page.evaluate(async ({listening: heard, interpreting: made, turn, translation, quietHalf, original}) => {
    const {conversation, listening, interpreting} = await import("/app.js");
    conversation.empty();
    const idle = {id: null, state: "idle", code: null, late: false, voice: null, voiceCode: null, missingTimes: [], reasoned: false, warns: false};
    listening.of = (side) => ({...quietHalf, ...heard[side]});
    interpreting.of = (side) => ({...idle, ...(side === "bottom" ? made : {})});
    if (turn || translation) conversation.update(conversation.add("top", original), {translation: translation ?? ""});
    else conversation.empty(); // draws
  }, {listening, interpreting, turn, translation, quietHalf, original: said.ar.short});
}

/** Fails if a message or its button is cut off, too small or over something else. */
export async function checkProblems(page, name) {
  const bad = await page.evaluate(() => {
    const found = [];
    const box = (e) => e.getBoundingClientRect();
    const inside = (a, b) => a.left >= b.left - 1 && a.right <= b.right + 1 && a.top >= b.top - 1 && a.bottom <= b.bottom + 1;
    const root = document.scrollingElement;
    if (root.scrollWidth > innerWidth || root.scrollHeight > innerHeight) found.push("the page scrolls");
    for (const half of document.querySelectorAll(".half")) {
      const problem = half.querySelector(".problem"), {side} = half.dataset;
      if (problem.hidden) continue;
      const parts = [problem.querySelector(".problem-text"), problem.querySelector(".pill")].filter(Boolean);
      const [lines, pill] = parts;
      if (!inside(box(problem), box(half))) found.push(`${side}: outside its half`);
      for (const part of parts) if (!inside(box(part), box(problem))) found.push(`${side}: ${part.className} is cut off`);
      if (lines.scrollWidth > lines.clientWidth + 1) found.push(`${side}: too wide`);
      if (lines.clientHeight < 28) found.push(`${side}: no room for the words`);
      if (lines.scrollHeight > lines.clientHeight + 1 && !lines.hasAttribute("data-below")) found.push(`${side}: more words, and nothing shows it`);
      if (pill && box(pill).height < 44) found.push(`${side}: a small button`);
      const talk = box(half.querySelector(".talk")), mine = box(problem);
      if (mine.top < talk.bottom - 1 && mine.bottom > talk.top + 1) found.push(`${side}: over the talk button`);
      const speech = half.querySelector(".speech");
      if (half.dataset.problem === "beside" && speech.clientHeight < 30) found.push(`${side}: no room for what was said (${speech.clientHeight})`);
    }
    return found;
  });
  assert.deepEqual(bad, [], name);
}

export default {
  async "problems: every code is a symbol and a line, on the right half"({open, shot}) {
    const page = await open({pair: {top: "ar", bottom: "en"}, width: 320, height: 568});
    await page.waitForLoadState("networkidle");
    for (const [name, state, wanted, actionAt] of table) {
      await put(page, state);
      assert.deepEqual(await shown(page), wanted, name);
      for (const [i, side] of ["top", "bottom"].entries()) {
        if (!wanted[i]) continue;
        const box = problem(page, side);
        const line = text("en", wanted[i]);
        assert.ok((await box.locator("p").first().textContent()) === line, name);
        assert.ok((await half(page, side).getByRole("status").textContent()).startsWith(line), `${name}: not announced`);
        assert.equal(await box.locator(".problem-text use").evaluate((e) => Boolean(document.querySelector(e.getAttribute("href")))), true, `${name}: no symbol`);
        assert.equal(await box.locator(".pill").count(), actionAt === side ? 1 : 0, `${name}: action`);
      }
      // What went wrong with a translation is said beside the original.
      if (state.interpreting?.state === "failed") {
        assert.equal(await words(page, "bottom").textContent(), said.ar.short, name);
        assert.deepEqual([await words(page, "bottom").getAttribute("lang"), await words(page, "bottom").getAttribute("dir")], ["ar", "rtl"]);
        assert.equal(await words(page, "bottom").isVisible(), true, name);
      }
      if (state.interpreting?.late) assert.equal(await note(page, "bottom").isVisible(), true, "the dots are gone");
      if (state.translation) assert.equal(await words(page, "bottom").textContent(), said.en.short, name);
      await checkProblems(page, name);
      await shot(page, `problem-${name.replaceAll(" ", "-")}`);
    }
    await put(page, {});
    assert.deepEqual(await shown(page), [null, null]);
    assert.equal(await words(page, "top").isVisible(), true);
  },

  async "problems: they fit every phone, turned around and with larger text"({open, shot}) {
    const rows = table.filter(([name]) => ["microphone refused", "microphone lost", "listening down", "listening sign_in", "translating not_translated", "translating down", "voice none"].includes(name));
    assert.equal(rows.length, 7);
    const phones = {usual: {}, sideways: {width: 844, height: 390}, "small-sideways": {width: 568, height: 320}, turned: {turned: true}, larger: {larger: true}, dark: {colorScheme: "dark"},
      iphone: {width: 320, height: 568, userAgent: iPhone}, android: {width: 360, height: 640, userAgent: android}};
    for (const [phone, {turned, larger, ...more}] of Object.entries(phones)) {
      const page = await open({pair: {top: "ar", bottom: "es"}, ...more});
      await page.waitForLoadState("networkidle");
      if (turned) await page.locator(".turn").click();
      for (const [name, state] of rows) {
        await put(page, state);
        if (larger) for (const size of await page.locator(".size").all()) { await size.click(); await size.click(); }
        await page.waitForTimeout(50);
        await checkProblems(page, `${phone}: ${name}`);
        // How to allow the microphone is in sight at once, on the smallest iPhone too.
        if (!larger) assert.equal(await page.locator(".problem-text[data-below]").count(), 0, `${phone}: ${name}: people have to scroll`);
        await shot(page, `problem-${phone}-${name.replaceAll(" ", "-")}`);
      }
      await page.context().close();
    }
  },

  async "problems: how to allow the microphone fits the browser, and claims no more"({open}) {
    const page = await open();
    const browsers = {
      allowInSafari: [iPhone],
      allowInChrome: [android],
      allowSomewhere: [
        "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/140.0.0.0 Mobile/15E148 Safari/604.1",
        "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148",
        "Mozilla/5.0 (Linux; Android 14; SM-S921B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/25.0 Chrome/121.0.0.0 Mobile Safari/537.36",
        "Mozilla/5.0 (Linux; Android 14; Pixel 8; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/140.0.0.0 Mobile Safari/537.36",
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Safari/605.1.15",
      ],
    };
    const got = await page.evaluate(async (browsers) => {
      const {howToAllow} = await import("/problems.js");
      return Object.values(browsers).map((agents) => [...new Set(agents.map((userAgent) => howToAllow({userAgent, maxTouchPoints: 0})))]);
    }, browsers);
    assert.deepEqual(got, Object.keys(browsers).map((name) => [name]));
    const iPad = await page.evaluate(async (userAgent) => (await import("/problems.js")).howToAllow({userAgent, maxTouchPoints: 5}), browsers.allowSomewhere.at(-1));
    assert.equal(iPad, "allowInSafari");
  },

  async "problems: how long each step is tried again"({open}) {
    const page = await open({clock: true});
    await page.waitForLoadState("networkidle");
    /** Runs a step that fails with these codes, the last one again and again. */
    const trying = async (step, errors, seconds = 40) => {
      await page.evaluate(async ({step, errors}) => {
        const {patience, patiently} = await import("/patience.js");
        const from = performance.now(), at = () => (performance.now() - from) / 1000;
        const got = globalThis.got = {tries: [], late: null, over: null, code: null};
        patiently(async () => {
          const [code, retryAfter] = errors[Math.min(got.tries.length, errors.length - 1)];
          got.tries.push(at());
          if (code) throw Object.assign(new Error(code), {code, retryAfter});
        }, {lasts: patience[step], onLate: () => { got.late = at(); }}).catch(({code}) => { got.code = code; }).finally(() => { got.over = at(); });
      }, {step, errors});
      await pass(page, seconds);
      return page.evaluate(() => got);
    };
    const near = (got, wanted, what) => {
      assert.equal(got.length, wanted.length, `${what}: ${got}`);
      got.forEach((at, i) => assert.ok(Math.abs(at - wanted[i]) < .9, `${what}: ${got}`));
    };
    const busy = await trying("listen", [["busy"]]);
    near(busy.tries, [0, .5, 1.5, 3.5, 7.5, 11.5, 15], "busy");
    near([busy.late, busy.over], [5, 15], "busy");
    near((await trying("listen", [["down"]], 3)).tries, [0], "down");
    near((await trying("listen", [["network"]], 8)).tries, [0, .5, 1.5, 3.5, 5], "network");
    const loading = await trying("translate", [["down"], ["slow"], ["down"], ["down"], ["down"], [null]], 20);
    near([...loading.tries, loading.late], [0, .5, 1.5, 3.5, 7.5, 11.5, 5], "a model that loads");
    assert.equal(loading.code, null);
    near([(await trying("translate", [["down"]])).over], [25], "no model");
    for (const code of ["wrong_language", "not_translated"]) near((await trying("translate", [[code]], 2)).tries, [0, 0], code);
    const limit = await trying("listen", [["limit", 3]], 8);
    near(limit.tries, [0, 3], "limit");
    assert.equal(limit.code, "limit");
    near((await trying("listen", [["limit", 60]], 2)).tries, [0], "a long limit");
    for (const code of ["sign_in", "not_allowed", "forbidden", "too_large", "internal"]) near((await trying("translate", [[code]], 2)).tries, [0], code);
  },

  async "problems: a busy translator is waited for, then people are asked, and nothing is said again"({open, allow, shot}) {
    allow(/status of 503/);
    const page = await open({pair: {top: "ar", bottom: "en"}, clock: true});
    const asked = [];
    let works = false;
    await page.route("**/api/translate", (route) => { asked.push(route.request().postDataJSON().text); return route.fulfill(works ? translated : refuse(503, "busy")); });
    await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(.2)}));
    // How often a screen reader is told something.
    await page.evaluate(() => {
      globalThis.told = [];
      for (const one of document.querySelectorAll(".spoken")) new MutationObserver(() => { if (one.textContent) told.push(one.textContent); }).observe(one, {childList: true});
    });
    await finish(page, "top", said.ar.short);
    await pass(page, 3.5);
    assert.deepEqual(await shown(page), [null, null]);
    assert.equal(await note(page, "bottom").isVisible(), true);
    await pass(page, 2.5);
    assert.deepEqual(await shown(page), [null, "waiting"]);
    assert.equal(await note(page, "bottom").isVisible(), true, "the dots are gone");
    await shot(page, "problem-flow-waiting");
    await pass(page, 11);
    await says(page, ["notYet", "busy"]);
    const before = asked.length;
    await pass(page, 20);
    assert.equal(asked.length, before, "it goes on by itself");
    await shot(page, "problem-flow-busy");
    assert.deepEqual(await page.evaluate(() => told), [text("en", "waiting"), text("en", "notYet"), text("en", "busy")]);
    works = true;
    await retry(page, "bottom").click();
    await until(async () => await words(page, "bottom").textContent() === said.en.short, "the translation");
    assert.deepEqual(await shown(page), [null, null]);
    assert.deepEqual([...new Set(asked)], [said.ar.short]);
  },

  async "problems: a busy listener keeps the sound, and clearing drops it"({open, allow, shot}) {
    allow(/status of 503/);
    const page = await open({clock: true, prepare: madeUpMicrophone});
    const sent = [];
    let works = false;
    await page.route("**/api/listen*", (route) => {
      sent.push(route.request().postDataBuffer()?.length ?? 0);
      return route.fulfill(works ? {json: {outcome: "heard", text: said.es.short, language: "es"}} : refuse(503, "busy"));
    });
    await page.route("**/api/translate", (route) => route.fulfill(translated));
    await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(.2)}));
    const talk = half(page, "top").locator(".talk");
    const speak = async () => {
      await talk.click();
      // Shortly after the voice, sound is still ignored.
      await until(async () => {
        await page.evaluate(() => { globalThis.hear?.(.1); });
        return await talk.getAttribute("data-state") === "listening";
      }, "listening");
      await page.evaluate(() => { hear(1); });
      const before = sent.length;
      await talk.click();
      await until(() => sent.length > before, "the sound");
    };
    await speak();
    await pass(page, 7);
    assert.deepEqual(await shown(page), ["waiting", null]);
    await shot(page, "problem-flow-listening-waiting");
    await pass(page, 11);
    await says(page, ["busy", "moment"]);
    await shot(page, "problem-flow-listening-busy");
    works = true;
    await retry(page, "top").click();
    await until(async () => await words(page, "bottom").textContent() === said.en.short, "the translation");
    assert.equal(await words(page, "top").textContent(), said.es.short);
    assert.equal(new Set(sent).size, 1, "it sent other sound");
    assert.deepEqual(await shown(page), [null, null]);
    // Clearing during the wait ends it.
    works = false;
    await speak();
    await page.locator(".clear").click();
    const after = sent.length;
    await pass(page, 10);
    assert.ok(sent.length <= after + 1, "it goes on after clear");
    assert.deepEqual(await shown(page), [null, null]);
  },

  async "problems: signing in again in another tab, and the conversation goes on"({open, say, allow, shot}) {
    allow(/status of 401/);
    const page = await open({pair: {top: "ar", bottom: "en"}});
    await say(page, "top", said.ar.short, said.en.short);
    let signedIn = false, asked = 0;
    await page.route("**/api/translate", (route) => { asked++; return route.fulfill(signedIn ? {json: {outcome: "translated", translation: said.ar.answer, pieces: [said.ar.answer]}} : refuse(401, "sign_in")); });
    await page.route("**/api/speak", (route) => route.fulfill({contentType: "audio/wav", body: silence(.2)}));
    await finish(page, "bottom", said.en.answer);
    await says(page, ["theyFix", "signInAgain"]);
    await shot(page, "problem-flow-sign-in");
    const link = problem(page, "bottom").getByRole("link", {name: "Sign in"});
    assert.deepEqual([await link.getAttribute("href"), await link.getAttribute("target")], ["/auth/login?return_to=/auth/signed-in", "_blank"]);
    await page.waitForTimeout(1500);
    assert.equal(asked, 1, "it tries again without a sign-in");
    const back = () => page.evaluate(() => { document.dispatchEvent(new Event("visibilitychange")); dispatchEvent(new Event("focus")); });
    await back(); // without having signed in
    await says(page, ["theyFix", "signInAgain"]);
    assert.equal(asked, 2, "coming back asks more than once");
    signedIn = true;
    await back();
    await until(async () => await words(page, "top").textContent() === said.ar.answer, "the translation");
    await says(page, [null, null]);
    assert.equal(await page.evaluate(async () => (await import("/app.js")).conversation.turns.length), 2, "the conversation is gone");
  },

  async "problems: the account page opens in a new tab only if there is a conversation"({open, allow}) {
    allow(/status of 403/);
    const page = await open();
    await put(page, heard("not_allowed", {canRetry: false}));
    const link = problem(page, "bottom").getByRole("link");
    assert.deepEqual([await link.getAttribute("href"), await link.getAttribute("target")], ["/auth/not-allowed", null]);
    await put(page, {...failed("not_allowed"), turn: true});
    assert.equal(await link.getAttribute("target"), "_blank");
    // Another website is also 403, and is not about the account.
    const other = await open();
    await other.route("**/api/translate", (route) => route.fulfill(refuse(403, "forbidden")));
    await finish(other, "top", said.es.short);
    await says(other, ["notYet", "noTranslating"]);
  },

  async "problems: the list of languages says the same"({open, allow, shot}) {
    allow(/Failed to load resource|ERR_|blocked .*api\/languages|status of/i);
    for (const [status, code, message, href] of [[401, "sign_in", "signInAgain", "/auth/login?return_to=/auth/signed-in"], [403, "not_allowed", "notAllowed", "/auth/not-allowed"], [0, "network", "noConnection"], [503, "down", "failed"]]) {
      let fails = true;
      const page = await open({pair: null, locale: "en-US", width: 320, height: 568, prepare: (page) => page.route("**/api/languages", (route) =>
        (!fails ? route.fallback() : status ? route.fulfill(refuse(status, code)) : route.abort()))});
      const panel = page.locator(".choice[data-side=top]");
      await panel.getByRole("alert").waitFor();
      assert.equal(await panel.getByRole("alert").textContent(), text("en", message));
      await shot(page, `problem-list-${code}`);
      fails = false;
      if (href) {
        assert.equal(await panel.getByRole("link").getAttribute("href"), href);
        await page.evaluate(() => dispatchEvent(new Event("focus")));
      } else {
        await page.waitForTimeout(450);
        await panel.getByRole("button", {name: "Try again"}).click();
      }
      await panel.getByRole("button", {name: "العربية"}).waitFor();
      await page.context().close();
    }
  },

  async "problems: the introduction takes the place of a message, which comes back"({open, servers, shot}) {
    const usual = servers.mouthpiece;
    servers.mouthpiece = (request) => (request.path === "/v1/info" ? usual.call(servers, request) : {status: 200, type: "audio/wav", body: silence(2)});
    for (const [name, {largest, turned, ...more}] of Object.entries({small: {}, largest: {largest: true}, turned: {turned: true}, sideways: {width: 568, height: 320}})) {
      const page = await open({pair: {top: "ar", bottom: "en"}, width: 320, height: 568, ...more});
      await page.waitForLoadState("networkidle");
      if (turned) await page.locator(".turn").click();
      const button = page.locator(".half[data-side=top] .guide"), list = page.locator(".half[data-side=top] .introduction");
      for (const [what, state, wanted] of [["down", heard("down"), ["noListening", "moment"]], ["refused", heard("microphone_refused"), ["theyFix", "refused"]]]) {
        await put(page, state);
        if (largest) for (const side of ["top", "bottom"]) for (let i = 0; i < 2; i++) await half(page, side).locator(".size").click();
        assert.deepEqual(await shown(page), wanted);
        assert.equal(await button.isVisible(), true);
        await checkProblems(page, `${name}: ${what}, before`);
        if (what === "down") assert.equal(await problem(page, "top").locator("[data-below]").count(), 0, `${name}: the button leaves the message no room`);
        await shot(page, `problem-guide-${name}-${what}`);
        await button.click();
        await until(async () => await button.getAttribute("data-speaking") !== null, "the introduction");
        assert.deepEqual(await shown(page), [null, wanted[1]], "the message covers the introduction");
        assert.equal(await list.isVisible(), true);
        assert.ok(await list.evaluate((e) => e.clientHeight) > 60, "the introduction has no room");
        await checkProblems(page, `${name}: ${what}, during`);
        await shot(page, `problem-introducing-${name}-${what}`);
        await page.waitForTimeout(450);
        await button.click();
        assert.deepEqual(await shown(page), wanted, "the message is gone");
        assert.equal(await list.isVisible(), false);
        assert.equal(await half(page, "top").getByRole("status").textContent(), "", "it is announced again");
      }
      await page.context().close();
    }
  },

  async "problems: the notice has the link to invite somebody, if there is sign-in"({open, say, shot}) {
    for (const accounts of [undefined, "/accounts", "https://example.com/"]) {
      const page = await open({width: 320, height: 568, prepare: (page) => page.route("**/api/languages", (route) => route.fulfill({
        json: {languages: ["ar", "en", "es"].map((code) => ({code, voices: []})), voices_known: true, hosted: "anthropic", accounts},
      }))});
      await page.waitForLoadState("networkidle");
      await page.locator(".about").click();
      const link = page.locator(".notice .people");
      assert.equal(Number(await link.isVisible()), accounts === "/accounts" ? 1 : 0, String(accounts));
      if (accounts !== "/accounts") continue;
      assert.deepEqual([await link.getAttribute("href"), await link.getAttribute("target")], ["/accounts", ""]);
      assert.equal(await link.innerText(), text("en", "invite"));
      await shot(page, "problem-owner-link");
      await page.waitForTimeout(450);
      await page.locator(".accept").click();
      await say(page, "top", said.es.short, said.en.short);
      await page.locator(".about").click();
      assert.equal(await link.getAttribute("target"), "_blank");
    }
  },

  async "problems: people have a button to invite, until there is a conversation"({open, say, shot}) {
    for (const [phone, size] of Object.entries({small: {width: 320, height: 568}, usual: {width: 390, height: 844}, sideways: {width: 568, height: 320}})) {
      for (const accounts of phone === "small" ? [undefined, "/accounts"] : ["/accounts"]) {
        const page = await open({...size, prepare: (page) => page.route("**/api/languages", (route) => route.fulfill({
          json: {languages: ["ar", "en", "es"].map((code) => ({code, voices: []})), voices_known: true, hosted: "none", accounts},
        }))});
        await page.waitForLoadState("networkidle");
        const link = page.locator(".invite");
        assert.equal(await link.isVisible(), Boolean(accounts), `${phone}, ${accounts}`);
        if (!accounts) continue;
        assert.equal(await link.getAttribute("href"), "/accounts");
        for (const code of phone === "small" ? languages : ["en"]) {
          if (phone === "small") {
            await page.locator(".globe").click();
            await page.waitForTimeout(450);
            await page.locator(".main-language li button", {has: page.locator(`.own[lang=${code}]`)}).click();
          }
          assert.equal((await link.innerText()).trim(), text(code, "invite"));
          const boxes = await page.locator(".seam > :is(a, button):visible").evaluateAll((all) => all.map((one) => one.getBoundingClientRect().toJSON()));
          for (const [i, a] of boxes.entries()) for (const b of boxes.slice(i + 1)) {
            assert.ok(a.right <= b.left || b.right <= a.left || a.bottom <= b.top || b.bottom <= a.top, `${phone}, ${code}: buttons overlap`);
          }
        }
        await shot(page, `invite-${phone}`);
        if (phone !== "usual") continue;
        await say(page, "top", said.es.short, said.en.short);
        assert.equal(await link.isVisible(), false, "leaving would end the conversation");
      }
    }
  },
};

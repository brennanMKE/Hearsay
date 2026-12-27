// Runs every case in cases/ in every browser. Start it with
// scripts/test-page.sh, which builds the server.

import assert from "node:assert/strict";
import {spawn} from "node:child_process";
import {readdirSync, writeFileSync} from "node:fs";
import {join} from "node:path";
import {after, before, describe, it} from "node:test";
import {hasMicrophone, launch, launchHearing, names, quiet} from "./browsers.mjs";
import {makeClip} from "./clips.mjs";
import {allSaid} from "./said.mjs";
import {stored} from "./stored.mjs";
import {startStandIns} from "./standins.mjs";

const {PAGE_DIR: dir, PAGE_SHOTS: shots, PAGE_PART: part = "1/1"} = process.env;
const [mine, parts] = part.split("/").map(Number);
const phone = {width: 390, height: 844};

const cases = [];
const folder = new URL("cases/", import.meta.url);
for (const file of readdirSync(folder).filter((name) => name.endsWith(".mjs")).sort()) {
  const {default: some} = await import(new URL(file, folder));
  cases.push(...Object.entries(some));
}

let servers, hearsay, address;
let log = "";

before(async () => {
  servers = await startStandIns();
  const speech = (url) => [{url, token_env: "MADE_UP_TOKEN"}];
  const file = join(dir, "settings.json");
  writeFileSync(file, JSON.stringify({
    earshot: speech(servers.urls.earshot),
    mouthpiece: speech(servers.urls.mouthpiece),
    translator: [{url: servers.urls.translator, model: "stand-in"}],
  }));
  hearsay = spawn(join(dir, "hearsay"), ["-addr", "127.0.0.1:0"], {
    cwd: dir, // so that a file it writes would be found
    env: {HEARSAY_SETTINGS: file, MADE_UP_TOKEN: "made-up", HOME: dir, TMPDIR: dir},
    stdio: ["ignore", "pipe", "pipe"],
  });
  process.on("exit", () => hearsay.kill());
  address = await new Promise((found, failed) => {
    for (const stream of [hearsay.stdout, hearsay.stderr]) {
      stream.on("data", (data) => {
        log += data;
        const at = log.match(/address=(127\.0\.0\.1:\d+)/);
        if (at) found(`http://${at[1]}/`);
      });
    }
    hearsay.on("exit", () => failed(new Error(`the server stopped: ${log}`)));
  });
});
after(() => { hearsay?.kill(); servers?.close(); });

/** Runs in the page first. "hosted" covers every wording, so it never shows. */
function acceptNotice() {
  try { localStorage.setItem("hearsay.notice", "hosted"); } catch { /* blocked, or not a page yet */ }
}

let turn = 0; // the parts take cases in turn
for (const browserName of names) {
  const here = cases.filter(() => turn++ % parts === mine - 1);
  describe(browserName, () => {
    let browser;
    before(async () => { browser = await launch(browserName); });
    after(() => browser?.close());
    for (const [name, run] of here) {
      const skip = run.microphone && !hasMicrophone(browserName) && "it has no fake microphone";
      it(name, {timeout: 60_000, skip}, () => runCase(browser, browserName, name, run));
    }
  });
}

/**
 * A case is a function. With microphone: true on it, it runs only where there is
 * a fake one. It gets what it needs:
 * - open({width, height, pair, clock, prepare, ...}) opens the page in a new
 *   profile and returns Playwright's page. pair is {top, bottom}, Spanish and
 *   English if left out. null opens it as a phone that has no pair yet. clock:
 *   true lets the case move the time with page.clock. prepare(page) runs before
 *   the page loads. hears is what the microphone hears, as in clips.mjs, in a
 *   browser of its own. before is a function that runs in the page before its
 *   own scripts. Anything else goes to browser.newContext.
 *   The notice of 0021 is already accepted; notice: true leaves that to the case.
 * - say(page, side, original, translation) adds a finished turn, without
 *   microphone or servers.
 * - shot(page, name) keeps a screenshot, with -shots.
 * - servers: the stand-ins.
 * - address: of the page.
 * - allow(pattern): what the console may say, for cases with failures.
 * Afterwards it checks what must be true after every case.
 */
async function runCase(browser, browserName, name, run) {
  servers.reset();
  const logged = log.length;
  const pages = [], hearing = [], consoles = [], elsewhere = [], allowed = [];
  let shooting = false;

  async function open({width = phone.width, height = phone.height, pair = {top: "es", bottom: "en"}, clock = false, prepare, hears, before, notice = false, ...more} = {}) {
    let used = browser;
    if (hears) hearing.push(used = await launchHearing(makeClip(dir, hears)));
    const context = await used.newContext({viewport: {width, height}, deviceScaleFactor: 2, ...more});
    // As one script, because Playwright does not promise an order for several.
    const first = [browserName !== "chromium" && quiet, !notice && acceptNotice, before].filter(Boolean);
    if (first.length) await context.addInitScript(first.map((run) => `(${run})();`).join("\n"));
    const page = await context.newPage();
    page.on("console", (message) => {
      // In WebKit, Playwright adds a style of its own for a screenshot.
      if (shooting && message.text().startsWith("Refused to apply a stylesheet")) return;
      // WebKit says this when a page is loaded again. It is about a feature that is not used.
      if (message.text().startsWith("This document is not cross-origin isolated")) return;
      // WebKit says this when a voice is stopped while it is still loading.
      if (message.text().includes("WebKitBlobResource error 1.")) return;
      consoles.push(message.text());
    });
    page.on("pageerror", (error) => consoles.push(String(error)));
    page.on("request", (request) => { if (!/^(blob|data):/.test(request.url()) && !request.url().startsWith(address)) elsewhere.push(request.url()); });
    if (clock) await page.clock.install();
    await prepare?.(page);
    await page.goto(pair ? `${address}?languages=${pair.top}-${pair.bottom}` : address);
    pages.push({page, url: page.url(), title: await page.title()});
    return page;
  }
  const say = (page, side, original, translation) => page.evaluate(async (turn) => {
    const {conversation} = await import("/app.js");
    const id = conversation.add(turn.side, turn.original);
    conversation.update(id, {translation: turn.translation});
    return id;
  }, {side, original, translation});
  const shot = async (page, file) => {
    if (!shots) return;
    shooting = true;
    await page.screenshot({path: join(shots, `${browserName}-${file}.png`)});
    shooting = false;
  };
  const allow = (pattern) => allowed.push(pattern);

  try {
    await run({open, say, shot, servers, allow, browserName, address});
    for (const {page, url, title} of pages) {
      if (page.isClosed()) continue;
      assert.equal(await page.title(), title, "the title changed");
      assert.equal(page.url(), url, "the address changed");
      const all = await stored(page);
      const {"hearsay.languages": pair = "es-en", "hearsay.notice": accepted = "local", "hearsay.turned": turned = "yes", "hearsay.main": main = "en", "hearsay.guide": guide = "heard", ...others} = all.local;
      assert.equal(guide, "heard", "more than a fixed word was stored for the guide");
      assert.equal(turned, "yes", "more than a fixed word was stored");
      assert.match(pair, /^[a-z]{2}-[a-z]{2}$/, "more than two codes were stored");
      assert.match(main, /^[a-z]{2}$/, "more than a code was stored for the main language");
      assert.match(accepted, /^(local|hosted)$/, "more than a fixed word was stored for the notice");
      assert.deepEqual({...all, local: others}, {local: {}, session: {}, cookies: "", databases: [], caches: []}, "something else was stored");
      const kept = JSON.stringify(all);
      for (const sentence of allSaid) assert.ok(!kept.includes(JSON.stringify(sentence).slice(1, -1)), "something said was stored");
    }
    const bad = consoles.filter((text) => !allowed.some((pattern) => pattern.test(text)));
    assert.deepEqual(bad, [], "the console is not empty");
    assert.deepEqual(elsewhere, [], "the page asked another website");
    assert.deepEqual(readdirSync(dir).filter((name) => !["hearsay", "settings.json"].includes(name) && !/^heard-.*\.wav$/.test(name)), [], "the server left a file");
    assert.ok(!/RIFF|UklGR/.test(log.slice(logged) + consoles.join("\n")), "sound was logged"); // a WAV file, also as base64
    for (const sentence of allSaid) assert.ok(!(log.slice(logged) + consoles.join("\n")).includes(sentence), "something said was logged");
  } finally {
    for (const {page} of pages) await page.context().close();
    for (const one of hearing) await one.close();
  }
}

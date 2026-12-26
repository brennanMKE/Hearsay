// Runs every case in cases/ in every browser. Start it with
// scripts/test-page.sh, which builds the server.

import assert from "node:assert/strict";
import {spawn} from "node:child_process";
import {readdirSync, writeFileSync} from "node:fs";
import {join} from "node:path";
import {after, before, describe, it} from "node:test";
import {launch, names, quiet} from "./browsers.mjs";
import {allSaid} from "./said.mjs";
import {stored} from "./stored.mjs";
import {startStandIns} from "./standins.mjs";

const {PAGE_DIR: dir, PAGE_SHOTS: shots} = process.env;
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
    env: {HEARSAY_SETTINGS: file, MADE_UP_TOKEN: "made-up"},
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

for (const browserName of names) {
  describe(browserName, () => {
    let browser;
    before(async () => { browser = await launch(browserName); });
    after(() => browser?.close());
    for (const [name, run] of cases) {
      it(name, {timeout: 60_000}, () => runCase(browser, browserName, name, run));
    }
  });
}

/**
 * Gives a case what it needs:
 * - open({width, height, pair, clock, prepare, ...}) opens the page in a new
 *   profile and returns Playwright's page. pair is {top, bottom}, Spanish and
 *   English if left out. null opens it as a phone that has no pair yet. clock:
 *   true lets the case move the time with page.clock. prepare(page) runs before
 *   the page loads. Anything else goes to browser.newContext.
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
  const pages = [], consoles = [], elsewhere = [], allowed = [];
  let shooting = false;

  async function open({width = phone.width, height = phone.height, pair = {top: "es", bottom: "en"}, clock = false, prepare, ...more} = {}) {
    const context = await browser.newContext({viewport: {width, height}, deviceScaleFactor: 2, ...more});
    if (browserName !== "chromium") await context.addInitScript(quiet);
    const page = await context.newPage();
    page.on("console", (message) => {
      // In WebKit, Playwright adds a style of its own for a screenshot.
      if (shooting && message.text().startsWith("Refused to apply a stylesheet")) return;
      // WebKit says this when a page is loaded again. It is about a feature that is not used.
      if (message.text().startsWith("This document is not cross-origin isolated")) return;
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
      const {"hearsay.languages": pair = "es-en", ...others} = all.local;
      assert.match(pair, /^[a-z]{2}-[a-z]{2}$/, "more than two codes were stored");
      assert.deepEqual({...all, local: others}, {local: {}, session: {}, cookies: "", databases: [], caches: []}, "something else was stored");
      const kept = JSON.stringify(all);
      for (const sentence of allSaid) assert.ok(!kept.includes(JSON.stringify(sentence).slice(1, -1)), "something said was stored");
    }
    const bad = consoles.filter((text) => !allowed.some((pattern) => pattern.test(text)));
    assert.deepEqual(bad, [], "the console is not empty");
    assert.deepEqual(elsewhere, [], "the page asked another website");
    for (const sentence of allSaid) assert.ok(!(log.slice(logged) + consoles.join("\n")).includes(sentence), "something said was logged");
  } finally {
    for (const {page} of pages) await page.context().close();
  }
}

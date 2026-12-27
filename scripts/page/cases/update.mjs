// Loading a newer page by itself (0050).

import assert from "node:assert/strict";
import {said} from "../said.mjs";

/** Opens the page with a server whose version can change, and counts. */
async function start(open, more) {
  const server = {version: "", works: true, asked: 0, loads: 0};
  const page = await open({clock: true, ...more, async prepare(page) {
    await more?.prepare?.(page);
    page.on("load", () => server.loads++);
    await page.route("**/version", (route) => {
      server.asked++;
      return server.works ? route.fulfill({json: {version: server.version}}) : route.fulfill({status: 503, json: {}});
    });
  }});
  server.version = await page.evaluate(() => document.querySelector("meta[name=version]").content);
  assert.match(server.version, /^[0-9a-f]{16}$/);
  return {page, server};
}
const back = (page) => page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
const stays = async (page, server, loads, why) => {
  await page.clock.runFor("00:20");
  await page.waitForTimeout(200);
  assert.equal(server.loads, loads, why);
};
async function loaded(page, server, loads) {
  for (let i = 0; i < 100 && server.loads < loads; i++) {
    await page.clock.runFor(1000).catch(() => {}); // it may go away in the meantime
    await page.waitForTimeout(50);
  }
  assert.equal(server.loads, loads);
  await page.waitForFunction(() => document.querySelector(".talk[aria-label]"));
}
/** The real server still has the old page, so the new one says that it is newest. */
const newest = async (page, server) => { server.version = await page.evaluate(() => document.querySelector("meta[name=version]").content); };

export default {
  async "update: coming back loads a newer page, once"({open}) {
    const {page, server} = await start(open);
    await back(page);
    await stays(page, server, 1, "it loaded the same page again");
    assert.equal(server.asked, 1);
    server.version = "newer";
    await back(page);
    await loaded(page, server, 2);
    await newest(page, server);
    await back(page);
    await stays(page, server, 2, "it loaded the page twice");
  },

  async "update: an open page asks by itself"({open}) {
    const {page, server} = await start(open);
    server.version = "newer";
    await page.clock.runFor("04:50");
    assert.equal(server.asked, 0);
    await page.clock.runFor("00:11");
    await loaded(page, server, 2);
  },

  async "update: a conversation stays until it is cleared"({open, say}) {
    const {page, server} = await start(open);
    await say(page, "top", said.es.short, said.en.short);
    server.version = "newer";
    await back(page);
    await stays(page, server, 1, "it took the conversation away");
    assert.equal(await page.locator(".half[data-side=bottom] .words").first().textContent(), said.en.short);
    await page.locator(".clear").click();
    await page.clock.runFor("00:03");
    assert.equal(server.loads, 1, "it went away under somebody's finger");
    await loaded(page, server, 2);
  },

  async "update: an open list stays"({open}) {
    const {page, server} = await start(open);
    await page.locator(".globe").click();
    server.version = "newer";
    await back(page);
    await stays(page, server, 1, "it took the list away");
    await page.locator(".main-language .round").click();
    await loaded(page, server, 2);
  },

  async "update: without a server nothing happens, and it tries again"({open, allow}) {
    allow(/503/);
    const {page, server} = await start(open);
    server.works = false;
    server.version = "newer";
    await back(page);
    await stays(page, server, 1, "it loaded a page that is not there");
    server.works = true;
    await loaded(page, server, 2);
  },

  "update: a recording stays": Object.assign(async ({open}) => {
    const {page, server} = await start(open);
    await page.locator(".half[data-side=bottom] .talk").click();
    await page.waitForFunction(async () => (await import("/app.js")).listening.of("bottom").state === "listening");
    server.version = "newer";
    await back(page);
    await page.clock.runFor("00:08");
    await page.waitForTimeout(200);
    assert.equal(server.loads, 1, "it took the recording away");
  }, {microphone: true}),
};

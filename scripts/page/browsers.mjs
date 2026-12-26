// Finds a Playwright that is already installed, with its browsers, and starts
// them so that they can't make a sound or ask for the real microphone.

import {existsSync, readdirSync} from "node:fs";
import {createRequire} from "node:module";
import {homedir} from "node:os";
import {join} from "node:path";

const require = createRequire(import.meta.url);

function* places() {
  if (process.env.PLAYWRIGHT_CORE) yield process.env.PLAYWRIGHT_CORE;
  yield "playwright-core"; // where Node looks by itself
  const npx = join(homedir(), ".npm", "_npx"); // what npx playwright leaves
  if (existsSync(npx)) for (const entry of readdirSync(npx)) yield join(npx, entry, "node_modules", "playwright-core");
}

function findPlaywright() {
  for (const place of places()) {
    try {
      const found = require(place);
      if (existsSync(found.chromium.executablePath())) return found;
    } catch { /* try the next one */ }
  }
  throw new Error("No Playwright with a Chromium was found. Set PLAYWRIGHT_CORE to the folder of an installed playwright-core.");
}

const playwright = findPlaywright();

export const names = ["chromium", "webkit"].filter((name) => existsSync(playwright[name].executablePath()));

// Playwright gives each browser a new profile and removes it afterwards.
export const launch = (name) => playwright[name].launch({
  headless: true,
  args: name === "chromium"
    ? ["--mute-audio", "--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"]
    : [],
});

/** Runs in the page before its own scripts. WebKit has no switches for these. */
export function quiet() {
  const play = HTMLMediaElement.prototype.play;
  HTMLMediaElement.prototype.play = function () { this.muted = true; return play.call(this); };
  if (navigator.mediaDevices) {
    navigator.mediaDevices.getUserMedia = () => Promise.reject(new DOMException("no microphone in this test", "NotAllowedError"));
  }
}

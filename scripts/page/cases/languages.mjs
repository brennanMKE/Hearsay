// The page's text in all of its languages (0022, 0030): that every message is
// there, and that it fits. Whether it is good language, only people can say:
// see docs/languages.md.

import assert from "node:assert/strict";
import {direction, languages, messages, say as text} from "../../../web/strings.js";
import {checkNotice} from "./notice.mjs";
import {android, checkProblems, iPhone, put, table} from "./problems.mjs";
import {checkLayout} from "./screen.mjs";

/** Each language in both halves: beside the next one, and beside the one before. */
const pairs = languages.map((top, i) => ({top, bottom: languages[(i + 1) % languages.length]}));
// The browser decides which steps to allow the microphone are shown. The usual
// phone has more room, so there each language is in one half only.
const phones = {
  small: {width: 320, height: 568, userAgent: iPhone, pairs},
  usual: {width: 390, height: 844, userAgent: android, pairs: pairs.filter((_, i) => i % 2 === 0)},
};

const setPair = (page, pair) => page.evaluate(async (pair) => {
  const {conversation} = await import("/app.js");
  conversation.empty();
  conversation.setLanguages(pair);
  conversation.setMain(pair.top); // so that each language has its turn
}, pair);
/** Until the page has fitted its text to the room. */
const frames = (page, count) => page.evaluate(async (count) => { while (count--) await new Promise(requestAnimationFrame); }, count);
const offers = (hosted) => (page) => page.route("**/api/languages", (route) => route.fulfill({
  json: {languages: languages.map((code) => ({code, voices: []})), voices_known: true, hosted},
}));
/** Every text and spoken label is marked as one of the two languages, for screen readers. */
const checkMarks = async (page, pair, where) => assert.deepEqual(await page.evaluate((pair) => {
  const unmarked = [], known = Object.values(pair);
  const marked = (el) => known.includes(el.closest("body [lang]")?.lang);
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walk.nextNode()) {
    const node = walk.currentNode;
    if (/\p{L}/u.test(node.data) && !marked(node.parentElement)) unmarked.push(node.data);
  }
  for (const el of document.querySelectorAll("body [aria-label]")) if (!marked(el)) unmarked.push(el.ariaLabel);
  return unmarked;
}, pair), [], `${where}: text without its language`);
const answered = (page) => page.waitForFunction(async () => (await import("/offers.js")).translatedBy() !== undefined);

/** One row for each pair of messages, so that every message is drawn once. */
const rows = Object.values(Object.fromEntries(table.map((row) => [row[2].join(), row])));

const cases = {};
for (const [phone, {pairs, ...viewport}] of Object.entries(phones)) {
  cases[`languages: the notice fits a ${phone} phone in all of them`] = async ({open, shot}) => {
    const found = [];
    for (const hosted of ["anthropic", "unknown"]) {
      const page = await open({...viewport, prepare: offers(hosted)});
      await answered(page);
      for (const pair of pairs) {
        await setPair(page, pair);
        await page.evaluate(() => { document.documentElement.style.fontSize = ""; document.querySelector(".about").click(); });
        for (const size of ["", "17px"]) { // an iPhone's usual size
          await page.evaluate((size) => { document.documentElement.style.fontSize = size; }, size);
          await frames(page, 3);
          const hidden = await checkNotice(page);
          if (hidden > 1) found.push(`${hosted} ${pair.top}-${pair.bottom} ${size}: ${hidden}`);
          if (!size) await shot(page, `languages-${phone}-notice-${hosted}-${pair.top}`);
        }
        await checkMarks(page, pair, `notice ${pair.top}-${pair.bottom}`);
        await page.evaluate(() => { document.querySelector(".notice").close(); });
      }
    }
    assert.deepEqual(found, [], "not everything is in sight");
  };

  cases[`languages: the first screen and every message fit a ${phone} phone in all of them`] = async ({open, say, shot}) => {
    const page = await open({...viewport, prepare: offers("none")});
    await answered(page);
    const scrolls = [];
    for (const pair of pairs) {
      const file = `languages-${phone}`;
      await put(page, {});
      await setPair(page, pair);
      await checkLayout(page);
      await shot(page, `${file}-first-${pair.top}`);
      // Real sentences of the two languages, with the button to clear.
      await say(page, "top", text(pair.top, "mistakes"), text(pair.bottom, "mistakes"));
      await checkLayout(page);
      await shot(page, `${file}-said-${pair.top}`);
      for (const row of rows) {
        const [name, state] = row;
        await put(page, state);
        await frames(page, 2);
        await checkProblems(page, `${pair.top}-${pair.bottom}: ${name}`);
        await checkMarks(page, pair, `${pair.top}-${pair.bottom}: ${name}`);
        if (name === "microphone refused" && await page.locator(".problem-text[data-below]").count()) scrolls.push(pair.bottom);
        if (["microphone refused", "translating not_translated"].includes(name)) await shot(page, `${file}-${name.replaceAll(" ", "-")}-${pair.top}`);
      }
    }
    assert.deepEqual(scrolls, [], "people have to scroll to the steps for the microphone");
  };
}

Object.assign(cases, {
  async "languages: every one has every message, in the same order, and none is still English"() {
    assert.equal(languages.length, 14);
    // Words that are the same in both, or symbols.
    const same = new Set(["cs letter", "de letter", "es letter", "fr letter", "it letter", "pt letter"]);
    for (const language of languages) {
      const {default: {text: own, dir, checked}} = await import(`../../../web/strings/${language}.js`);
      assert.deepEqual(Object.keys(own), messages, language);
      assert.ok(["ltr", "rtl"].includes(dir) && typeof checked === "boolean", language);
      assert.equal(direction(language), dir);
      for (const [message, words] of Object.entries(own)) {
        const what = `${language} ${message}`;
        assert.ok(typeof words === "string" && words.trim() === words && words, what);
        if (language !== "en") assert.equal(words === text("en", message), same.has(what), `${what} is English`);
        assert.equal(/Hearsay|Safari|Chrom|Anthropic/.test(words), /Hearsay|Safari|Chrom|Anthropic/.test(text("en", message)), `${what}: a name is missing, or there is one too many`);
        assert.doesNotMatch(words, /\.\.\.|'|"| {2}/, `${what}: typewriter signs`);
        // A sentence ends like one, and a label does not.
        assert.equal(/[.。।]$/.test(words), text("en", message).endsWith("."), `${what}: its end`);
      }
    }
  },
});

export default cases;

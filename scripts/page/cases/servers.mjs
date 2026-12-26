// The stand-in servers, reached from the page through Hearsay, as 0017 and
// 0018 will use them.

import assert from "node:assert/strict";
import {said} from "../said.mjs";

export default {
  async "a turn goes through the stand-in servers"({open, servers}) {
    const page = await open();
    servers.hears = {text: said.es.short, language: "es"};
    const got = await page.evaluate(async () => {
      const post = (path, type, body) => fetch(path, {method: "POST", headers: {"Content-Type": type}, body});
      const heard = await (await post("api/listen?language=es", "audio/wav", new Uint8Array(100))).json();
      const translated = await (await post("api/translate", "application/json", JSON.stringify({text: heard.text, from: "es", to: "en"}))).json();
      const sound = await post("api/speak", "application/json", JSON.stringify({text: translated.pieces[0], language: "en"}));
      return {heard, translated, type: sound.headers.get("Content-Type")};
    });
    assert.equal(got.heard.text, said.es.short);
    assert.equal(got.translated.translation, said.en.short);
    assert.equal(got.type, "audio/wav");
    assert.equal(servers.requests.at(-1).json.language, "en");
  },
};

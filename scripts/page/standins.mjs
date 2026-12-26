// Stand-ins for Earshot, the translation model and Mouthpiece, on free ports of
// 127.0.0.1. They understand only the sentences in said.mjs.

import {createServer} from "node:http";
import {translations} from "./said.mjs";

const json = (status, body) => ({status, type: "application/json", body: JSON.stringify(body)});

/** An answer like that of a real speech server that fails, such as "busy". */
export const failure = (status, code) => json(status, {error: {code, message: "stand-in"}});

/** Silence as a WAV file, 24 kHz mono, 16 bits. */
export function silence(seconds = .1) {
  const data = Math.round(seconds * 24000) * 2, wav = Buffer.alloc(44 + data);
  wav.write("RIFF", 0); wav.writeUInt32LE(36 + data, 4); wav.write("WAVEfmt ", 8);
  wav.writeUInt32LE(16, 16); wav.writeUInt16LE(1, 20); wav.writeUInt16LE(1, 22);
  wav.writeUInt32LE(24000, 24); wav.writeUInt32LE(48000, 28); wav.writeUInt16LE(2, 32); wav.writeUInt16LE(16, 34);
  wav.write("data", 36); wav.writeUInt32LE(data, 40);
  return wav;
}

function readRecording(body) {
  const language = body.toString("latin1").match(/name="language"\r\n\r\n([^\r]*)/)?.[1];
  const at = body.indexOf("RIFF"); // as Earshot's encodeWAV writes it, with 44 bytes before the samples
  if (at < 0) return {language};
  const length = body.readUInt32LE(at + 40), rate = body.readUInt32LE(at + 24);
  let loudest = 0;
  for (let i = 0; i < length; i += 2) loudest = Math.max(loudest, Math.abs(body.readInt16LE(at + 44 + i)));
  return {language, seconds: length / 2 / rate, loudest: loudest / 0x8000};
}

const usual = {
  /** The next recording is this: set hears before a turn. */
  hears: {text: "", language: "es"},
  earshot(request) {
    return this.hears.text ? json(200, this.hears) : failure(422, "no_speech");
  },
  translator(request) {
    const said = request.json.messages.at(-1).content.replace(/<\/?speech>/g, "");
    const content = translations.get(said);
    return content ? json(200, {choices: [{message: {content}, finish_reason: "stop"}]}) : failure(500, "unknown_sentence");
  },
  voices: {en: ["female", "male"], es: ["female"], ar: ["male"]},
  mouthpiece(request) {
    if (request.path === "/v1/info") return json(200, {language_voices: this.voices, formats: ["wav"]});
    return {status: 200, type: "audio/wav", body: silence()};
  },
};

/**
 * servers.earshot, .translator and .mouthpiece answer a request
 * {path, body, json} with {status, type, body}, or a promise of it. A case can
 * replace them; every case starts with the usual ones. servers.requests lists
 * what arrived, as {name, path, json}, and for Earshot also language and the
 * recording's seconds and loudest sample, from 0 to 1.
 */
export async function startStandIns() {
  const servers = {requests: [], urls: {}};
  servers.reset = () => { Object.assign(servers, usual, {hears: {...usual.hears}}); servers.requests.length = 0; };
  servers.reset();
  const running = await Promise.all(["earshot", "translator", "mouthpiece"].map(async (name) => {
    const server = createServer(async (request, response) => {
      const parts = [];
      try { for await (const part of request) parts.push(part); } catch { return; } // hung up
      const body = Buffer.concat(parts);
      const asked = {name, path: request.url, body};
      if (request.headers["content-type"]?.startsWith("application/json")) asked.json = JSON.parse(body);
      if (name === "earshot") Object.assign(asked, readRecording(body));
      servers.requests.push(asked);
      const answer = await servers[name](asked);
      response.writeHead(answer.status, {"Content-Type": answer.type});
      response.end(answer.body);
    });
    await new Promise((done) => server.listen(0, "127.0.0.1", done));
    servers.urls[name] = `http://127.0.0.1:${server.address().port}`;
    return server;
  }));
  servers.close = () => { for (const server of running) { server.close(); server.closeAllConnections(); } };
  return servers;
}

// Makes what the fake microphone hears: a list of seconds of quiet, and of
// "speech", which is clips/pharmacy-es.wav. That is a macOS voice, made with
// say -v Paulina: "¿Dónde está la farmacia?"

import {existsSync, readFileSync, writeFileSync} from "node:fs";
import {join} from "node:path";

const rate = 16000;
const file = readFileSync(new URL("clips/pharmacy-es.wav", import.meta.url));
const speech = file.subarray(file.indexOf("data") + 8);
export const speechSeconds = speech.length / 2 / rate;

/** Returns the path of a WAV file in the folder. */
export function makeClip(folder, parts) {
  const path = join(folder, `heard-${parts.join("-")}.wav`);
  if (existsSync(path)) return path;
  const data = Buffer.concat(parts.map((part) => (part === "speech" ? speech : Buffer.alloc(Math.round(part * rate) * 2))));
  const header = Buffer.alloc(44);
  header.write("RIFF", 0); header.writeUInt32LE(36 + data.length, 4); header.write("WAVEfmt ", 8);
  header.writeUInt32LE(16, 16); header.writeUInt16LE(1, 20); header.writeUInt16LE(1, 22);
  header.writeUInt32LE(rate, 24); header.writeUInt32LE(rate * 2, 28); header.writeUInt16LE(2, 32); header.writeUInt16LE(16, 34);
  header.write("data", 36); header.writeUInt32LE(data.length, 40);
  writeFileSync(path, Buffer.concat([header, data]));
  return path;
}

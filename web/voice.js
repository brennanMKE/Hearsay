// Plays sounds, one at a time, on one audio element for as long as the page is
// open. An iPhone lets an element play by itself only after it has played
// something inside a tap, and then only that element.

import {failure} from "./ask.js";
import {encodeWAV} from "./earshot/wav.mjs";

const stalled = 5; // seconds without progress before a sound counts as cut off

export function createVoice(element = new Audio()) {
  const silence = URL.createObjectURL(new Blob([encodeWAV([new Float32Array(1600)], 16000)], {type: "audio/wav"}));
  // Slower must not be deeper. It is the usual, but older browsers have other names.
  for (const name of ["preservesPitch", "webkitPreservesPitch", "mozPreservesPitch"]) if (name in element) element[name] = true;
  let end = null; // ends the sound under way
  let loaded = silence;

  // An address is given back only once the element has another one. WebKit
  // complains in the console if it is still reading the old one.
  function load(url) {
    const old = loaded;
    element.src = loaded = url;
    if (old !== silence) URL.revokeObjectURL(old);
  }

  function start(url, rate) {
    stop();
    return new Promise((resolve, reject) => {
      let last = -1, checks = 0;
      const watch = setInterval(() => {
        checks = element.currentTime === last ? checks + 1 : 0;
        last = element.currentTime;
        if (checks >= stalled) finish(failure("interrupted"));
      }, 1000);
      const finish = (error) => {
        if (end !== finish) return;
        end = null;
        clearInterval(watch);
        if (error) element.pause();
        if (error) reject(error);
        else resolve();
      };
      end = finish;
      element.onended = () => finish();
      element.onerror = () => finish(failure("unplayable"));
      // Such as by a phone call. An event from an earlier sound finds it playing.
      element.onpause = () => { if (element.paused && !element.ended) finish(failure("interrupted")); };
      load(url);
      element.defaultPlaybackRate = element.playbackRate = rate;
      element.play().catch(({name}) => finish(failure(name === "NotAllowedError" ? "refused" : "unplayable")));
    });
  }

  function stop() {
    element.pause();
    end?.(failure("stopped"));
  }

  return {
    /** Call it directly from a tap, so that sound may play later without one. */
    unlock() { if (!end) start(silence, 1).catch(() => {}); },
    /**
     * Resolves when the sound, a Blob, is over. An error has a code: stopped,
     * refused if the browser wants a tap first, interrupted, or unplayable.
     */
    play: (sound, rate = 1) => start(URL.createObjectURL(sound), rate),
    stop,
    /** Also lets go of the last sound. */
    clear() {
      stop();
      load(silence);
    },
  };
}

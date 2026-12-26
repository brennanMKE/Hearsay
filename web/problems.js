// What each code means to people: a symbol, a short line from strings.js, and
// what they can do. It decides whose half says it, and draws nothing.
//
// Many codes share a line. Nobody is blamed, and a code that is not known here
// gets the general line.

import {otherSide, sides} from "./conversation.js";

/** The half of the phone's owner, who can sign in and change its settings. */
const owner = "bottom";

const kinds = {
  nothing_heard: "nothingHeard",
  microphone_refused: "refused",
  microphone_unsupported: "otherBrowser",
  microphone_missing: "noMicrophone", microphone_busy: "noMicrophone", microphone_failed: "noMicrophone", microphone_lost: "noMicrophone",
  busy: "busy", limit: "busy",
  down: "down", slow: "down",
  network: "noConnection",
  wrong_language: "notTranslated", not_translated: "notTranslated",
  too_large: "tooLong",
  sign_in: "signInAgain", not_allowed: "notAllowed",
  no_voice: "noVoice",
  refused: "tapToHear", interrupted: "tapToHear", unplayable: "tapToHear",
};
/** The group of a code. */
export const kindOf = (code) => (Object.hasOwn(kinds, code) ? kinds[code] : "unknown");

const symbols = {
  nothingHeard: "microphone", keepSpeaking: "microphone",
  refused: "no-microphone", otherBrowser: "no-microphone", noMicrophone: "no-microphone", noListening: "no-microphone",
  waiting: "hourglass", busy: "hourglass", moment: "hourglass", theyFix: "hourglass", notYet: "hourglass",
  noConnection: "offline", signInAgain: "person", notAllowed: "lock",
  noVoice: "no-voice", voiceDown: "no-voice", tapToHear: "voice",
};

/**
 * What a half says:
 *   message  of strings.js; more is a second one, on how to do it
 *   symbol   in index.html
 *   action   null, "retry", "signIn" or "account"
 *   what     to try again: "listening" or "translation"
 *   side     whose turn that is
 *   filler   only for a half that has nothing else to show
 */
const line = (message, values = {}) => ({message, more: null, symbol: symbols[message] ?? "warning", action: null, ...values});

/** The kinds that only the phone's owner can do something about. */
const forOwner = {
  refused: () => line("refused", {more: howToAllow()}),
  otherBrowser: () => line("otherBrowser"),
  signInAgain: () => line("signInAgain", {action: "signIn"}),
  notAllowed: () => line("notAllowed", {action: "account"}),
};

/** The sound is kept, and its words can still be had. */
const comesLater = ["busy", "down", "noConnection", "signInAgain"];

const talking = ({state}) => state === "starting" || state === "listening";

/**
 * What both halves say now, {top, bottom}, or null for nothing.
 * @param {{top: object, bottom: object}} listening from its of(side)
 * @param {{top: object, bottom: object}} interpreting from its of(side)
 */
export function problemsFor(listening, interpreting) {
  const found = {};
  const put = (side, said) => { found[side] ??= said; }; // the first one stays
  const somebodyTalks = sides.some((side) => talking(listening[side]));
  const again = (what, side) => (somebodyTalks ? {} : {action: "retry", what, side});

  function putForOwner(kind) {
    put(owner, forOwner[kind]());
    put(otherSide(owner), line("theyFix"));
  }

  // Someone who is speaking is told only that they may go on, if that is true.
  for (const side of sides) {
    if (talking(listening[side])) found[side] = comesLater.includes(kindOf(listening[side].code)) && line("keepSpeaking");
  }

  for (const side of sides) {
    const {state, code, late, canRetry} = listening[side];
    if (talking(listening[side])) continue;
    if (!code) {
      if (state === "finishing" && late) put(side, line("waiting"));
      continue;
    }
    const kind = kindOf(code);
    if (forOwner[kind]) putForOwner(kind);
    else if (["nothingHeard", "noMicrophone", "tooLong"].includes(kind)) put(side, line(kind));
    else {
      put(side, line(kind === "down" ? "noListening" : kind, canRetry ? again("listening", side) : {}));
      put(otherSide(side), line("moment", {filler: true}));
    }
  }

  for (const side of sides) {
    const {state, code, late, voiceCode} = interpreting[side];
    if (state === "translating" && late) put(side, line("waiting"));
    else if (state === "failed") {
      const kind = kindOf(code);
      if (forOwner[kind]) putForOwner(kind);
      else if (kind === "tooLong") {
        put(side, line("notTranslated"));
        put(otherSide(side), line("tooLong"));
      } else {
        put(side, line({down: "noTranslating", unknown: "noTranslating"}[kind] ?? kind, again("translation", side)));
        put(otherSide(side), line(kind === "notTranslated" ? "sayOtherwise" : "notYet"));
      }
    } else if (voiceCode && !somebodyTalks) {
      const kind = kindOf(voiceCode);
      if (forOwner[kind]) putForOwner(kind);
      else put(side, line(["noVoice", "tapToHear"].includes(kind) ? kind : "voiceDown"));
    }
  }
  return Object.fromEntries(sides.map((side) => [side, found[side] || null]));
}

/** What to say if the list of languages did not come. */
export function listProblem(code) {
  const kind = kindOf(code);
  if (forOwner[kind]) return forOwner[kind]();
  return line(["busy", "noConnection"].includes(kind) ? kind : "failed", {action: "retry"});
}

/** Whether it may work once somebody comes back from another tab. */
export const waitsForAccount = (code) => code === "sign_in" || code === "not_allowed";

/**
 * Where a link of an action leads. The page to sign in always opens in a new
 * tab, and the other one only if a conversation would be lost.
 */
export const linkOf = (action, {hasConversation}) => ({
  signIn: {href: "/auth/login?return_to=/auth/signed-in", newTab: true},
  account: {href: "/auth/not-allowed", newTab: hasConversation},
}[action]);

/**
 * The message on how to allow the microphone. A page can't know whether it was
 * the browser, the phone or a tap on "no", so it only says where to look. Where
 * the browser is not one of the two that it knows, it says no more than that.
 */
export function howToAllow({userAgent, maxTouchPoints} = navigator) {
  const isApple = /iPhone|iPad|iPod/.test(userAgent) || (/Macintosh/.test(userAgent) && maxTouchPoints > 1); // an iPad says that it is a Mac
  // Other browsers name themselves, and pages inside other apps have no Version.
  if (isApple && /Version\/[\d.]+.* Safari\//.test(userAgent) && !/(CriOS|FxiOS|EdgiOS|OPiOS|OPT|GSA|DuckDuckGo|Ddg)\//.test(userAgent)) return "allowInSafari";
  if (/Android/.test(userAgent) && /Chrome\//.test(userAgent) && !/; wv\)|(EdgA|SamsungBrowser|OPR|Firefox|DuckDuckGo|Ddg|YaBrowser|Vivaldi)\/|Version\//.test(userAgent)) return "allowInChrome";
  return "allowSomewhere";
}

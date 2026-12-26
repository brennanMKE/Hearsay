// The conversation, in memory only. Never store, log or send it from here.
// It knows nothing about drawing, sound or servers.

export const sides = ["top", "bottom"];
export const otherSide = (side) => (side === "top" ? "bottom" : "top");

/**
 * A turn is one thing that somebody said:
 * {id, side, original, translation, crossedOut, replaces}. side is who spoke,
 * and "" is text that is not known yet. replaces is the id of the turn that this
 * one corrects, or null. A turn never changes: update makes a new one with the
 * same id.
 *
 * @param {{top: string, bottom: string}} pair language codes, or "" for a side
 *   that has not chosen yet
 * @param {string} first the main language, which all buttons and messages are in
 */
export function createConversation(pair, first = "en") {
  let languages = {...pair};
  let main = first;
  let turns = [];
  let lastId = 0;
  let ending = new AbortController();
  const listeners = new Set();

  const changed = () => { for (const listener of listeners) listener(); };

  function change(id, values) {
    const at = turns.findIndex((turn) => turn.id === id);
    if (at < 0) return false;
    turns = turns.with(at, Object.freeze({...turns[at], ...values}));
    changed();
    return true;
  }

  const conversation = {
    get languages() { return {...languages}; },
    get main() { return main; },
    /** Oldest first. */
    get turns() { return [...turns]; },
    get latest() { return turns.at(-1); },
    /**
     * Aborts when the conversation is emptied. Give it to fetch, and stop the
     * microphone and the voice with it. Read it again for each turn.
     */
    get signal() { return ending.signal; },

    /** Starts a turn and returns its id. */
    add(side, original = "", {replaces = null} = {}) {
      if (!sides.includes(side)) throw new Error("a side is top or bottom");
      const id = ++lastId; // never used again, so a late answer finds nothing
      turns = [...turns, Object.freeze({id, side, original, translation: "", crossedOut: false, replaces})];
      changed();
      return id;
    },
    /** Fills in {original} or {translation}. False if the turn is gone. */
    update(id, {original, translation}) {
      const values = {};
      if (original !== undefined) values.original = original;
      if (translation !== undefined) values.translation = translation;
      return change(id, values);
    },
    /** Or takes it back, with false. False if the turn is gone. */
    crossOut: (id, crossedOut = true) => change(id, {crossedOut}),

    /** Forgets everything that was said, and ends the work on it. */
    empty() {
      turns = [];
      const ended = ending;
      ending = new AbortController();
      ended.abort();
      changed();
    },
    /** Another pair empties the conversation, which is in the old languages. */
    setLanguages(next) {
      if (sides.every((side) => next[side] === languages[side])) return;
      languages = {top: next.top, bottom: next.bottom};
      conversation.empty();
    },
    /** Keeps everything that was said. */
    setMain(code) {
      if (code === main) return;
      main = code;
      changed();
    },
    /** Calls listener after every change. Returns a function that stops it. */
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
  return conversation;
}

/** What a side reads of a turn: its own words, or the other's translated. */
export const wordsFor = (side, turn) => (side === turn.side ? turn.original : turn.translation);

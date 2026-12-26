// Plays one sentence with the microphone closed and open, and asks how it
// sounded. Nothing is recorded, stored or sent: the microphone's samples only
// reach meter.js, which reports when they start.

const $ = (id) => document.getElementById(id);
const voice = $("voice"); // the only audio element, as the real page plans
const session = navigator.audioSession; // Safari only

const settle = 1000;      // ms between closing the microphone and playing
const longestWait = 5000; // ms to wait for the microphone, or for the voice to start
const reopenings = 3;

// mic: whether it is open while the sentence plays. type: the audio session's.
// The order matters. "Never opened" must come first, and echo cancellation off
// comes last, because WebKit is reported to keep the quiet route afterwards.
const steps = [
  {name: "Never opened", title: "Listen to the voice",
    todo: "Silent mode is off. Remember how loud this is: you compare the others with it.", first: true},
  {name: "Never opened, silent mode on", title: "Turn silent mode on",
    todo: "Use the switch or Action button on the side, or Control Center. Then play."},
  {name: "Open, silent mode on", title: "Now with the microphone",
    todo: "Leave silent mode on. The iPhone asks for the microphone: tap Allow.", mic: true},
  {name: "Open", title: "Turn silent mode off",
    todo: "Then play. The microphone stays open.", mic: true},
  {name: "Closed again", title: "Microphone closed again",
    todo: "The microphone closes when you tap, and the voice plays a second later."},
  {name: "Closed again, session playback", title: "Closed, another setting",
    todo: "The microphone is closed. This asks the iPhone for its normal playback sound.",
    type: "playback", needsSession: true},
  {name: "Reopen", title: "How fast does it reopen?",
    todo: `Count aloud, “one, two, three…”, and keep counting. Tap the button ${reopenings} times. The microphone closes by itself after each one.`,
    reopen: true},
  {name: "Open, session play-and-record", title: "Open, another setting",
    todo: "The microphone opens again, then the voice plays.", mic: true, type: "play-and-record", needsSession: true},
  {name: "Open, echo cancellation off", title: "Open, without echo cancellation",
    todo: "The last one. The microphone opens again, then the voice plays.", mic: true, echo: false},
].filter((step) => session || !step.needsSession);

const where = {name: "where", ask: "Where did it come from?",
  hint: "The top may join in quietly on a normal iPhone. Choose Earpiece only if it was faint, like a phone call.",
  answers: ["Bottom speaker", "Earpiece", "Heard nothing"]};
const loudness = {name: "loudness", ask: "Compared with the first time?",
  answers: ["Louder", "Same", "A bit quieter", "Much quieter"]};
const quality = {name: "quality", ask: "How did it sound?", answers: ["Clear", "Dull", "Crackling"]};
const prompted = {name: "prompted", ask: "Did the iPhone ask for permission again?", answers: ["No", "Yes"]};

let at = -1;     // the step shown
let mic = null;  // the open microphone
let visit = 0;   // goes up when a step is left, so late answers are dropped
const results = new Map();

const wait = (ms) => new Promise((done) => setTimeout(done, ms));

function setSession(type) {
  if (session) try { session.type = type; } catch { /* the result shows the type in use */ }
}

// Opens the microphone the way Earshot's capture.mjs does, with times in ms
// from start. Stops everything again if the step was left in the meantime.
// Waits for the first block of samples, or, with until "sound", for the first
// one that isn't digital silence.
async function openMic({echo = true, type = "auto"}, start, current, until = "block") {
  closeMic();
  setSession(type); // before asking: "playback" would end the microphone
  const context = new AudioContext();
  let stream;
  const close = () => {
    stream?.getTracks().forEach((track) => track.stop());
    if (context.state !== "closed") context.close().catch(() => {});
  };
  const since = () => Math.round(performance.now() - start);
  try {
    context.resume().catch(() => {}); // while the tap still counts
    stream = await navigator.mediaDevices.getUserMedia({
      audio: {echoCancellation: echo, noiseSuppression: true, autoGainControl: true, channelCount: 1},
    });
    const times = {granted: since()};
    if (!current()) throw new DOMException("The step was left", "AbortError");
    const track = stream.getAudioTracks()[0];
    mic = {echo, type, track, close};
    track.addEventListener("ended", showMic);
    showMic();
    await context.audioWorklet.addModule("meter.js");
    const node = new AudioWorkletNode(context, "meter",
      {numberOfOutputs: 0, channelCount: 1, channelCountMode: "explicit"});
    const arrived = new Promise((done) => {
      node.port.onmessage = ({data}) => {
        times[data] = since();
        if (data === until) done();
      };
    });
    context.createMediaStreamSource(stream).connect(node);
    await Promise.race([arrived, wait(longestWait)]);
    if (!current()) throw new DOMException("The step was left", "AbortError");
    const got = track.getSettings();
    return {times: {...times}, echo: got.echoCancellation, rate: context.sampleRate};
  } catch (error) {
    if (mic?.close === close) closeMic();
    else close();
    throw error;
  }
}

function closeMic() {
  mic?.close();
  mic = null;
  showMic();
}

function showMic() {
  const open = mic?.track.readyState === "live";
  $("mic").hidden = at < 0;
  $("mic").textContent = open ? "🔴 Microphone open. Nothing is recorded." : "⚪️ Microphone closed";
}

// Resolves when the sentence has played, or should have.
async function play() {
  voice.pause();
  voice.currentTime = 0;
  let onEnd;
  const ended = new Promise((done) => { onEnd = () => done(true); });
  voice.addEventListener("ended", onEnd, {once: true});
  try {
    await Promise.race([voice.play(), wait(longestWait)]);
    const played = await Promise.race([ended, wait(longestWait + 5000)]);
    return played === true;
  } finally {
    voice.removeEventListener("ended", onEnd);
  }
}

async function runPlay(step, result, start, current) {
  const {echo = true, type = "auto"} = step;
  if (step.mic) {
    const same = mic?.track.readyState === "live" && mic.echo === echo && mic.type === type;
    if (!same) {
      status("Opening the microphone…");
      result.mic = await openMic(step, start, current);
    }
  } else {
    const wasOpen = Boolean(mic);
    closeMic();
    setSession(type);
    if (wasOpen) await wait(settle);
  }
  if (!current()) return;
  status("Playing…");
  const finished = await play();
  if (!current()) return;
  result.session = session?.type;
  result.finished = finished;
  if (step.mic) result.micState = mic?.track.readyState !== "live" ? "ended" : mic.track.muted ? "muted" : "";
  status(finished ? "" : "The sound did not finish. Answer anyway, or play it again.");
  $("main").textContent = "▶ Play again";
  ask(step.first ? [where, quality] : [where, loudness, quality]);
}

async function runReopen(step, result, start, current) {
  result.times ??= [];
  status("Opening the microphone…");
  const {times} = await openMic({}, start, current, "sound");
  closeMic();
  setSession("playback"); // what the real page would do before speaking
  result.times.push(times);
  status(`${result.times.length} of ${reopenings}: first sound after ${times.sound ?? `more than ${longestWait}`} ms`);
  if (result.times.length < reopenings) return;
  $("main").hidden = true;
  ask([prompted]);
}

async function run() {
  if (at < 0) return show(0);
  if (at >= steps.length) return copy();
  const start = performance.now();
  const step = steps[at];
  const mine = visit;
  const current = () => mine === visit;
  const result = results.get(step) ?? {};
  results.set(step, result);
  problem("");
  $("main").disabled = true;
  $("questions").hidden = $("next").hidden = true;
  try {
    await (step.reopen ? runReopen : runPlay)(step, result, start, current);
    delete result.error;
  } catch (error) {
    if (!current()) return;
    result.error = error.name;
    status("");
    problem(explain(error));
  } finally {
    if (current()) $("main").disabled = false;
  }
}

function explain(error) {
  switch (error.name) {
    case "NotAllowedError":
      return "The iPhone did not allow it. If you refused the microphone, reload this page, start again and tap Allow. " +
        "If it doesn’t ask, allow the microphone for this site in Safari’s page menu or in Settings. You can also skip this step.";
    case "NotFoundError":
      return "No microphone was found. You can skip this step.";
    case "NotReadableError":
      return "The microphone could not be opened. End any phone call, close other apps that use it, and try again.";
    default:
      return `That did not work (${error.name}). Try again, or skip this step.`;
  }
}

function status(text) { $("status").textContent = text; }

function problem(text) {
  $("problem").textContent = text;
  $("problem").hidden = !text;
}

function ask(questions) {
  const form = $("questions");
  form.replaceChildren(...questions.map(({name, ask, hint, answers}) => {
    const set = document.createElement("fieldset");
    const legend = document.createElement("legend");
    legend.textContent = ask;
    set.append(legend);
    if (hint) {
      const p = document.createElement("p");
      p.textContent = hint;
      set.append(p);
    }
    for (const answer of answers) {
      const label = document.createElement("label");
      const input = document.createElement("input");
      input.type = "radio";
      input.name = name;
      input.value = answer;
      label.append(input, answer);
      set.append(label);
    }
    return set;
  }));
  form.hidden = false;
  answered();
}

// Keeps the answers, and offers Next when there is nothing left to ask.
function answered() {
  const form = $("questions");
  const answers = Object.fromEntries(new FormData(form));
  const silent = answers.where === "Heard nothing";
  for (const set of form.querySelectorAll("fieldset")) {
    const {name} = set.querySelector("input");
    set.hidden = silent && name !== "where";
    if (set.hidden) delete answers[name];
  }
  results.get(steps[at]).answers = answers;
  const asked = form.querySelectorAll("fieldset:not([hidden])").length;
  $("next").hidden = Object.keys(answers).length < asked;
}

function show(index) {
  visit++;
  at = index;
  voice.pause();
  problem("");
  status("");
  $("intro").hidden = true;
  $("questions").hidden = $("next").hidden = true;
  $("main").hidden = $("main").disabled = false;
  const done = at >= steps.length;
  $("step").hidden = $("skip").hidden = done;
  $("result").hidden = !done;
  if (done) {
    closeMic();
    setSession("auto");
    $("progress").textContent = "Finished";
    $("title").textContent = "Thank you";
    $("main").textContent = "Copy the result";
    $("result").after($("main"), $("status")); // the phone is asked for first
    writeResult();
  } else {
    const step = steps[at];
    $("progress").textContent = `Step ${at + 1} of ${steps.length}`;
    $("title").textContent = step.title;
    $("todo").textContent = step.todo;
    $("main").textContent = step.reopen ? "🎙 Open the microphone" : "▶ Play";
  }
  showMic();
  scrollTo(0, 0);
  $("title").focus({preventScroll: true});
}

const shown = ({granted, block}) => `allowed ${granted}, first block ${block ?? "none"}`;

function line(step, number) {
  const result = results.get(step);
  const parts = [];
  if (result?.error) parts.push(`error ${result.error}`);
  const answers = Object.values(result?.answers ?? {});
  if (step.reopen) {
    result?.times?.forEach((times, i) => parts.push(`\n   ${i + 1}: ${shown(times)}, first sound ${times.sound ?? "none"}`));
    if (answers.length) parts.push(`\n   asked permission again: ${answers[0]}`);
  } else {
    parts.push(...answers);
    if (result?.finished === false) parts.push("sound did not finish");
    if (result?.micState) parts.push(`microphone ${result.micState}`);
    if (result?.session) parts.push(`session ${result.session}`);
    if (result?.mic) {
      const {echo, rate, times} = result.mic;
      parts.push(`\n   echo cancellation ${echo ?? "unknown"}, ${rate} Hz\n   ${shown(times)}`);
    }
  }
  return `${number}. ${step.name}: ${parts.join(", ").replaceAll(", \n", "\n") || "skipped"}`;
}

function writeResult() {
  $("text").value = [
    "Hearsay sound test",
    `Phone: ${$("phone").value.trim() || "not given"}`,
    `Browser: ${navigator.userAgent}`,
    `Audio session setting: ${session ? "available" : "not available"}`,
    "Times are ms after the tap.",
    "",
    ...steps.map((step, i) => line(step, i + 1)),
  ].join("\n");
}

async function copy() {
  try {
    await navigator.clipboard.writeText($("text").value);
    status("Copied");
  } catch {
    $("text").focus();
    $("text").select();
    status("Could not copy. The text is selected: use Copy in the menu.");
  }
}

$("main").addEventListener("click", run);
$("next").addEventListener("click", () => show(at + 1));
$("skip").addEventListener("click", () => show(at + 1));
$("questions").addEventListener("change", answered);
$("questions").addEventListener("submit", (event) => event.preventDefault());
$("phone").addEventListener("input", writeResult);
addEventListener("pagehide", closeMic);

if (!globalThis.isSecureContext) {
  problem("This page can’t use the microphone, because its address doesn’t start with https://. Open it over HTTPS.");
  $("main").hidden = true;
} else if (!navigator.mediaDevices?.getUserMedia || !globalThis.AudioWorkletNode) {
  problem("This browser can’t use the microphone here. Open the page in Safari on an iPhone with a current iOS.");
  $("main").hidden = true;
}

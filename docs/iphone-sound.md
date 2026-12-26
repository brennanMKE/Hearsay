# iPhone sound while the microphone is open

For issue 0013. **Not answered yet:** it needs a real iPhone. The test page is `web/soundtest/`, served at `/soundtest/`.

## Run the test

About 3 minutes, on an iPhone, in Safari, over HTTPS.

1. Disconnect headphones and Bluetooth audio. Turn silent mode off and set the volume to about half.
2. Close other tabs that used sound or the microphone. Open `/soundtest/` in a new tab, because WebKit is reported to keep the sound route after the microphone closes, even across reloads ([326286](https://bugs.webkit.org/show_bug.cgi?id=326286)).
3. Tap **Start** and follow the steps. Keep the volume and the way you hold the phone the same.
4. At the end, type the iPhone model and iOS version, tap **Copy the result**, and paste it below. Safari's user agent doesn't give the real iOS version.

Nothing is recorded, stored or sent. The page only measures when samples start to arrive.

To repeat it, close the tab and open a new one.

## Results

Phone, iOS and date: _not run_

| Step | Speaker | Loudness | Quality |
|---|---|---|---|
| 1. Never opened | | (reference) | |
| 2. Never opened, silent mode on | | | |
| 3. Open, silent mode on | | | |
| 4. Open | | | |
| 5. Closed again | | | |
| 6. Closed again, session `playback` | | | |
| 8. Open, session `play-and-record` | | | |
| 9. Open, echo cancellation off | | | |

| 7. Reopen, ms after the tap | Allowed | First block | First sound |
|---|---|---|---|
| 1 | | | |
| 2 | | | |
| 3 | | | |

Asked for permission again:

- **Allowed:** `getUserMedia` resolved.
- **First block:** samples arrive, perhaps only digital silence.
- **First sound:** the first sample that isn't zero. Speech before this is lost.

Steps 6 and 8 are left out, and the rest renumbered, if Safari has no `navigator.audioSession`.

## Choosing

**Keep the microphone open** if step 4 or 8 comes from the bottom speaker, is clear, and is the same or only a bit quieter, and step 3 can be heard. If only step 8 passes, set the session to `play-and-record`. This is the simpler page: no reopening, and no words lost at the start of a turn. The page must still ignore the microphone while the voice speaks.

**Otherwise close it between turns,** if step 5 or 6 is about as loud and clear as step 1, and reopening doesn't ask for permission. If only step 6 passes, set the session to `playback` after closing, and back to `auto` before opening. Then judge the first sound:

- Under about 0.5 s: show that it is listening only once sound arrives.
- Longer: people will lose their first word. Show a clear "wait" state, and try it with people before building more.

These limits are proposals, not measurements.

The page can do both: `keepMicrophoneOpen` in `web/app.js` is the choice. It is `false`, to close it, until this test is done. The page shows the stop square at the first sound that isn't zero, or after 1 second of zeros. It doesn't set the audio session yet. It plays everything on one audio element (`web/voice.js`), with a moment of silence at each tap on a talk button. A tap stops the voice before the microphone opens or closes, and with either choice the microphone is ignored while the voice plays and for 0.4 seconds after, which is `afterVoice` in `web/interpreting.js`.

**If neither works,** or it asks for permission every time, don't choose from this table. Bring the result to Brennan.

Step 9 is a comparison. Without echo cancellation Hearsay hears itself more, so use it only if it is the only one that sounds right.

One iPhone answers for that model and iOS version only. Try a second one before M3 if possible.

## What is reported about WebKit

Read on 2026-12-25. These are reports by other people, not tested here.

- Opening the microphone makes other sound quieter. The bug is still open ([236219](https://bugs.webkit.org/show_bug.cgi?id=236219)), and a report from 2026 says that turning off echo cancellation doesn't solve the routing ([218012](https://bugs.webkit.org/show_bug.cgi?id=218012)).
- On iOS 27.0, an open microphone with echo cancellation used the loudspeaker but crackled. Without it, the sound was clean but came faintly from the earpiece. One person found the crackle gone in 27.2 ([326286](https://bugs.webkit.org/show_bug.cgi?id=326286)).
- Sound is of lower quality while the microphone is open ([311451](https://bugs.webkit.org/show_bug.cgi?id=311451)).
- In WebKit's code, a page that is still playing when the microphone closes keeps the microphone's sound mode ([MediaSessionManagerCocoa.mm](https://github.com/WebKit/WebKit/blob/main/Source/WebCore/platform/audio/cocoa/MediaSessionManagerCocoa.mm), `updateSessionState`). So stop the voice before closing the microphone.
- The session type `playback` ends an open microphone ([Audio Session](https://www.w3.org/TR/audio-session/#microphone-track-source)). That is why the page uses it only when closed.
- An audio element ignores the silent switch, but Web Audio obeys it, says a WebKit developer ([252746](https://bugs.webkit.org/show_bug.cgi?id=252746), 2023).
- Muting with `mediaSession.setMicrophoneActive(false)` instead of closing was suggested, but a report from iOS 26.4 says it didn't help (236219). It is not in the test.

## The page

- `clip.wav` is macOS's Samantha voice, made with `say`: "The train to the city leaves at nine fifteen, from platform four."
- The microphone is opened as Earshot's `capture.mjs` does it: a new audio context each time, and the same settings.
- **The server must** send `microphone=(self)` if it sends a `Permissions-Policy`, answer `Range` requests for the clip, which Safari needs, and redirect `/soundtest` to `/soundtest/`.

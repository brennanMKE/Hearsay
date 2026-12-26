# Hands-free: which of the two languages was it?

Issue 0033. Measured 2026-12-25 and 26 with 451 synthetic clips, sent to Earshot one at a time without a language.

**Recommendation: drop it for now,** and keep one button per person. Sentences are guessed well, but short answers are not, and in the worst case the answer goes to the wrong person without a sign. Look again if Earshot can choose between two given languages: see "What would change this".

## Results

Voices of macOS, without noise. "Short" is 1 to 3 words, such as "yes", "thank you", "half past three", a number or a name. "Long" is 3 to 8 words.

| | Short, guessed right | Long, guessed right |
|---|---|---|
| Clearer voices | 89 of 110 | 42 of 42 |
| Robotic voices | 70 of 128 | 49 of 51 |

**Synthetic voices are easier than people:** they read clearly, in silence. The exception is macOS's robotic voices. Earshot often misunderstood those in Korean even when it was told the language, so the truth for people may lie between the two rows, or below both.

The clearer voices, short answers only. "Taken for English" is the harmful mistake when the other person speaks English:

| Spoken | Right | Taken for English | Taken for a third language |
|---|---|---|---|
| English | 28 of 28 | – | 0 |
| Spanish | 22 of 28 | 2 | 4 |
| Korean | 13 of 14 | 0 | 1 |
| French | 7 of 10 | 1 | 2 |
| German | 7 of 10 | 2 | 1 |
| Ukrainian | 3 of 10 | 1 | 6, of them 4 Russian |
| Chinese | 9 of 10 | 1 | 0 |

With robotic voices, Spanish was right in 16 of 28 (6 taken for English) and Korean in 14 of 42 (3 taken for English).

- **"네" was never right:** 0 of 4 voices, always taken for Japanese. "Sí" was right with 1 voice of 4, and became "C." or "Hmm." in English.
- **"No" and "okay"** sound alike in several languages, so nothing can settle them from the sound alone.
- **Noise makes it much worse.** With noise 10 dB below the voice, short Spanish answers were right in 13 of 28 and Korean in 15 of 28. English stayed at 27 of 28.
- **"네" may never be sent.** Earshot's browser module takes less than 0.25 s of sound for a click. It dropped all four "네" clips, which last about 0.2 s, and a few other short ones, such as two "no" in Spanish. At a lower volume, it also dropped some "yes", "sí" and "oui".

## Choosing between only two languages

Earshot can't be asked for this today. It takes one language or none, and `language_probability` is `null` with its current engine.

- **Asking twice, once per language, doesn't settle it.** Both answers come without a score, and both can look fine: "No." and "No.", or "Sí." and "C.". It would also cost about 1 s more.
- **"Not English, so the other one" helps.** English was almost never taken for anything else. With this rule, the clearer voices leave 7 of 82 short answers on the wrong side, in place of 21 wrong guesses. But the rule was found on these same clips, needs a second request, and does nothing for a pair without English.

## What a wrong guess means for a turn

- **A third language:** the turn fails, and the person has to say it again.
- **The other language of the pair:** "Sí" is written as "C.", translated into Spanish, and spoken to the person who said it. The other person hears nothing useful, and nothing shows that it went wrong.

If one turn in three is a short answer, which is an assumption, then 7 to 14 of 100 turns by a Spanish speaker would be guessed wrong, and 2 to 7 of 100 would go to the wrong person. English was guessed right, so over a whole conversation that is about one wrong guess in every 14 to 28 turns. A tap makes none.

## Speed

| | Median |
|---|---|
| Earshot, language given | 1.02 s |
| Earshot, language not given | 1.88 s |

Same 138 clips. Hands-free also waits 0.6 s for the pause and 0.25 s in case the person goes on. So the text would be ready about 2.7 s after the last word, in place of 1.0 s after a tap. With translation and voice, the first sound comes at about 3.5 s, past the 3 s target.

## Headphones and the voice in the microphone

This part is reasoning, not a test.

- **With the phone's speaker,** the microphone hears Hearsay's voice and would translate it back. Earshot's modules can ignore all sound until 0.3 s after the voice stops. Then nobody can interrupt, and an answer that starts early loses its first words. Short answers would suffer most.
- **Headphones stop that, but fit two strangers badly.** A phone usually plays to one place, so either the wearer or the other person hears nothing. A Bluetooth headset also tends to become the microphone, far from the other person. Sharing earbuds with a stranger is unpleasant.
- **They fit one person who only listens,** such as at a talk. That is a different feature, with one known language, so it needs no guess.
- The phone also can't tell a third person or a television from the two people talking.

## What would change this

1. **Ask Earshot for a choice between given languages,** with a probability for each. Whisper works these out inside when it detects a language. It would remove the third-language mistakes and let the page ask when it isn't sure.
2. Then measure it with recordings of people, and with a phone in a noisy room.

A smaller step needs no guess: tap a button to start, and let a pause end the turn. It saves the second tap, but adds the 0.85 s wait.

## Not tested

People, accents, a phone's microphone, real rooms, someone who mixes languages, and pairs without English. The clips also didn't go through the browser's cutting before they were sent; that was run separately. One or two voices is few for French, German, Ukrainian and Chinese, and nobody who speaks these languages has checked the clips.

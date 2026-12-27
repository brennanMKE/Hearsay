# Languages

What people have checked, and how somebody can check a language. Last changed 2026-12-26.

**Nobody has checked any of the text.** Claude wrote it, and compared each language with the English once more. All 14 languages are offered anyway, unchecked and with their voices. That is a default until Brennan decides (issue 0005), and it can be undone.

| Language | Page text | Voice, by ear |
|---|---|---|
| Arabic `ar` | Not checked | Not checked |
| Chinese, simplified `zh` | Not checked | Not checked |
| Czech `cs` | Not checked | Not checked |
| English `en` | Not checked | Somebody has listened to it |
| French `fr` | Not checked | Not checked |
| German `de` | Not checked | Not checked |
| Hindi `hi` | Not checked | Not checked |
| Italian `it` | Not checked | Not checked |
| Korean `ko` | Not checked | Somebody has listened to it |
| Persian `fa` | Not checked | Not checked |
| Portuguese, as in Brazil `pt` | Not checked | Not checked |
| Russian `ru` | Not checked | Not checked |
| Spanish `es` | Not checked | Not checked |
| Ukrainian `uk` | Not checked | Not checked |

- **Page text** also means the pages for signing in.
- **Voice:** a machine could write down what every voice said. That does not show whether it sounds right. "Somebody has listened to it" is from the [plan](plan.md). There is no date, and it does not say whether they speak the language.
- Checking the page does not check the translations.

## How to check a language

You need to speak it well, and to read English. It takes no programming.

1. Open the page with the language on the bottom half, such as `/?languages=en-fr`. Choose it with the globe button too, for the buttons and messages. Read the notice, and then talk a little.
2. Open the file of the language in [`web/strings/`](../web/strings) next to [`en.js`](../web/strings/en.js). Both have the same messages in the same order. The first lines say which form of address and which country were chosen.
3. Do the same with `internal/signin/words_<code>.go` and `words_en.go`, if somebody will sign in in that language.
4. Tap the wave button on the top half, with the language there, and listen to the voice. Then have the language on the bottom half, and tap the question mark.

Look at these first:

- **The notice**, from `translates` to `computerVoice`. Does it say clearly that Hearsay saves nothing, that the words go or may go to a company that may keep them, that there are mistakes, and that nobody should rely on it in an emergency?
- **The large words** `prompt`, `wait` and `speakNow`. Would your grandmother know what to do? Does `prompt` sound like one tap, and not like holding the button down?
- **The guide**, from `howTap` to `howAgain`. It is spoken to people who have never used Hearsay. Does it sound natural and polite, and is it clear what to tap?
- **`crossOut`, `crossedOut` and `undo`.** They mean drawing a line through a sentence that is wrong, not deleting it. `clear` empties the whole conversation.
- **`allowInSafari` and `allowInChrome`.** Does a phone in your language use the same names?
- **Address.** Is it polite to a stranger of any age, and right for a woman and a man?

These are the ones that Claude was least sure of:

| Language | Look at |
|---|---|
| Arabic | The imperatives are masculine, as in most apps. `letter` is ع, the symbol for the text size |
| Chinese | `prompt` 点一下再说话, `crossOut` 划掉 |
| Czech | `allowInSafari`: Safari's own name for the settings is odd. `busy` |
| French | `undo` "Ne plus barrer", `prompt` "Touchez" |
| German | `prompt` without "Sie". On the sign-in pages an owner is a "Hauptkonto" |
| Hindi | `crossOut` वाक्य काट दें, because काटना also means to hang up. टैप करें |
| Italian | `undo` "Non barrare più". Short forms on buttons, but Lei in sentences |
| Korean | `translates` says 통역, the other messages 번역. `crossOut` 취소선 긋기 |
| Persian | `prompt` لمس کنید, `letter` ف. Safari has no Persian, so its steps name nothing |
| Portuguese | Whether it is also fine in Portugal. `translates` says "our conversation" |
| Russian | `notTranslated` "Вот слова на языке оригинала", `mistakes` |
| Spanish | "computadora" is not used in Spain |
| Ukrainian | `notTranslated` "Ось слова мовою оригіналу". `allowInSafari` |

Where the menu names come from: Safari's from the iOS 26.5 simulator, and Chrome's from the text of Chromium for computers. Chrome on Android was not looked at. In English, Spanish and Arabic the steps for Safari only describe the name.

## After a check

- Change the text, and set `checked: true` in the language's file in `web/strings/`. The page does nothing with it yet.
- Write "Checked" and the date in the table, without the person's name.
- Run `scripts/test-page.sh -only languages`. It finds missing messages, and text that does not fit a small phone.

If Brennan decides that an unchecked language may not be offered, take it out of the list in [`web/strings.js`](../web/strings.js). The page offers only what is there and what the servers have.

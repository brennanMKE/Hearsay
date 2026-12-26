# "They were told…"

Issue 0028. Measured 2026-12-25 with qwen3-vl-30b, on typed sentences, one request at a time. Would translating the result back show the speaker a mistake?

**Recommendation: drop it.** It shows blunt mistakes well. It showed none of the five known mistakes that the app still makes, and about as many of its alarms were false as true. Do amounts of money in code instead, as was done for clock times: see "What to do instead".

## How it was judged

- 52 made-up sentences, each with a right and a wrong translation. 42 mistakes were **planted**. 10 are **known**: real answers from issues 0003 and 0004.
- Before the first run, each sentence got a list of words that must be in the text told back, and words that must not. The text "looks wrong" if one is missing or present. The same list was used for the right and the wrong translation.
- All texts were then read once more. A false alarm "by reading" means that a number, a person, an action or a form of address differs from what was said.
- The bar for building it was written after the first results: it must show most of the known mistakes that are still open, and raise more true alarms than false ones on the app's own translations. It fails both.
- Nobody who speaks these languages has checked the sentences.

## Mistakes shown

| | App's prompt | A prompt asking for a literal translation |
|---|---|---|
| Planted | 37 of 42 | 40 of 42 |
| Known | 4 of 10 | 4 of 10 |
| Known, and still open | 0 of 5 | 0 of 5 |
| Right translation, but looks wrong | 6 of 52 | 6 of 52 |

By kind, with the app's prompt:

| Kind | Mistakes shown | Right, but looks wrong |
|---|---|---|
| Times | 10 of 10 | 1 of 10 |
| Numbers and doses | 10 of 10 | 2 of 10 |
| Who does what | 6 of 8 | 1 of 8 |
| "Not" | 5 of 5 | 0 of 5 |
| Form of address | 3 of 12 | 2 of 12 |
| Other words | 7 of 7 | 0 of 7 |

- **It repeats the model's own confusion.** "Te echo mucho de menos" became "Je te manque", which is "you miss me". Told back, it was "Te echo mucho de menos" again. "I missed you" did the same.
- **It hides rudeness.** English has one "you", and the prompt asks for polite words. A Korean phrase like "loved one", said to a lost child, came back as "dear".
- **It alarms when the Korean is right.** 선생님, the polite word chosen in issue 0004, came back as "sir" for "ma'am" and as "teacher" for "miss". A right 15,000 won came back as 5,000.
- By reading, 4 of the 52 right ones clearly differ and 1 is odd. The rule's other two alarms are harmless, and it missed "Take it at noon" told back as "Come at noon".

The planted mistakes are easy: another number gives another number. The known ones say more, but they are few.

## The app's own translations

| | Wrong | Of those, shown | Right, but looks wrong |
|---|---|---|---|
| The same 52 sentences, through the app | 8 | 3 | 3 of 44 |
| 71 clock times, without the app's fix for them | 21 | 19 | 2 of 50 |
| 40 prices in won, into Korean and Chinese | 6 | 5 | 0 of 34 |

- The first and second rows' false alarms are by reading; the rules also give 3 and 3, but not all for the same sentences. "Wrong" for the clock times is what the app's check flagged, and one or two of those can be argued.
- The app already notices all 21 wrong times without another request.
- In the first row, the three shown were a price and two "I miss you" sentences that became "I think of you". The five hidden ones were forms of address, two of them "tú" to a stranger. One of those five looked wrong for another reason: "Give her half a tablet" came back as "Take half a pill".

## Time

A short sentence took 0.41 s more (median), and 90% within 0.51 s. The clock sentences took 0.51 s, and 90% within 0.69 s. It could run while the voice speaks, so it need not delay it. But it keeps the model busy, and could hold up the next turn.

## What to do instead

**Prices can be wrong by ten times.** "Fifteen thousand won" became 150,000 in Korean, and "forty thousand" became 400,000. Of 20 amounts in words, 4 were wrong by ten times, one was written wrongly and one was in the wrong currency. The same 20 amounts in digits were all right. Nothing in the app noticed this then; issue 0038 added a check.

Writing large numbers as digits, and checking that they are in the translation, would catch these with no extra request. It may be rare in speech, because Earshot tends to write amounts as digits. But it can mishear them: it wrote "fifteen thousand won" as "15,001" and "forty thousand won" as "400001", in the only three clips with "won" that were tried, all of them wrong. Only the original on the speaker's half shows that, and telling the translation back would not explain it.

The original on the speaker's half stays the main protection.

## Not tested

- Whether a person would notice a difference in a small line, or trust it too much. These counts assume a perfect reader, so they are the best case.
- Real conversations, misheard speech and earlier turns as context. The sentences were typed, and the few clips used synthetic voices, which are easier than people.
- A different model for the way back. It might not share the first one's confusions, but there is no second good one at home.

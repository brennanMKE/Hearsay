package translate

// manners says how to address a stranger politely in each language. The
// speaker can't read the translation, so they would never know it was rude.
// English is left out: it has one "you", and "sir" or "ma'am" is safe.
//
// The model copies the examples closely, so measure any change to them. For
// Spanish, "usted" alone turned "come at noon" into "coma", which is "eat".
// For Hindi, "आप" alone made "once a day" lose its "once" more often.
// For Korean, listing the words to avoid made the model use them more.
var manners = map[string]string{
	"ar": `respectful wording, with سيدي or سيدتي for "sir" or "ma'am"`,
	"cs": "vykání",
	"de": "Sie",
	"es": `usted, as in "venga a las dos" for "come at two"`,
	"fa": `شما, as in "بیایید" and "می‌خواهید"`,
	"fr": "vous",
	"hi": `आप, as in "आइए" and "दीजिए"`,
	"it": "Lei",
	"ko": `해요체, as in "같이 가세요". "Ma'am", "miss" and "you" are all 선생님`,
	"pt": `"você" or "o senhor", "a senhora"`,
	"ru": "Вы",
	"uk": "Ви",
	"zh": "您",
}

package signin

import (
	"slices"
	"strconv"
	"strings"
)

// words is all that the sign-in pages say in one language. They are here and
// not in web/strings.js because these pages work without a script. Three texts are
// a title, a sentence and the button, unless it says otherwise. Nobody who speaks
// the languages has read them yet; see docs/languages.md.
type words struct {
	language, direction string
	welcome             [3]string
	notAllowed          [3]string
	account             string
	failed              [3]string
	unavailable         [3]string
	signedIn            [3]string
	signOut             [3]string

	// Each of these links has a title, a sentence for somebody who isn't signed
	// in, and one for somebody who is.
	setUp, recover, invited        [3]string
	needsCode                      string // for an invite, if the accounts are elsewhere
	create, another                string // the other choice on those pages
	beOwner, beMember              string // the button to agree
	getsAccess                     string // above the account
	hasAccess, badLink, tooMany    [3]string
	list                           listWords
	badLabel, tooManyOpen, lastOne string
}

// listWords are for the page where people invite others, and an owner removes them.
type listWords struct {
	Title, You, Owner               string
	Invite, InviteFor, InviteHint   string
	MakeInvite, SendInvite, HowSend string
	Scan, Copy, Copied              string // for a new invite
	Open, Until, Cancel             string
	Remove, RemoveNow, Back         string
}

// written has the language for everybody else first. Each has a file of its own,
// so that somebody who speaks it can read it beside words_en.go.
var written = []words{
	english, arabic, chinese, czech, french, german, hindi, italian, korean, persian, portuguese, russian, spanish, ukrainian,
}

// wordsFor picks the language that the browser likes best, from its
// Accept-Language header.
func wordsFor(header string) words {
	best, liked := written[0], 0.0
	for part := range strings.SplitSeq(header, ",") {
		tag, rest, _ := strings.Cut(part, ";")
		primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		quality := 1.0
		if q, ok := strings.CutPrefix(strings.TrimSpace(rest), "q="); ok {
			quality, _ = strconv.ParseFloat(q, 64)
		}
		i := slices.IndexFunc(written, func(w words) bool { return w.language == primary })
		if i >= 0 && quality > liked {
			best, liked = written[i], quality
		}
	}
	return best
}

package server

import (
	"math"
	"sync"
	"time"
)

// The limits stop a program that runs away, not people. A quick turn is about
// 8 requests in 10 seconds: some listening, one translation, and one request to
// speak each sentence. An account can go on at that speed without end, and can
// save up enough for two very long answers of 60 sentences each. Everybody
// together can do twice what one account can, so one that runs away leaves half
// for the others. The speech servers do one request at a time, so more would
// only wait.
var (
	accountRate = rate{burst: 120, perSecond: 1}
	overallRate = rate{burst: 240, perSecond: 2}
)

// A translation can cost money, so there is a limit on those for a day too: 25
// hours of talking without a pause at one a minute, for an account. The burst is
// a day's worth, and comes back over a day.
var (
	accountDay = rate{burst: 1500, perSecond: 1500 / day}
	overallDay = rate{burst: 3000, perSecond: 3000 / day}
)

const day = 24 * 60 * 60.0

type rate struct{ burst, perSecond float64 }

// bucket holds how many requests can still be sent.
type bucket struct {
	left float64
	at   time.Time // when left was right
	now  int       // requests of the account that are not answered yet
}

func (b *bucket) fill(r rate, now time.Time) {
	if b.at.IsZero() {
		b.left = r.burst
	} else if passed := now.Sub(b.at).Seconds(); passed > 0 {
		b.left = min(r.burst, b.left+passed*r.perSecond)
	}
	b.at = now
}

// limits counts in memory, so a restart forgets it. There is one bucket for each
// account that had access since the start, so the map stays small.
type limits struct {
	forOne, forAll rate

	mu       sync.Mutex
	overall  bucket
	accounts map[string]*bucket
	reported time.Time
}

func newLimits(forOne, forAll rate) *limits {
	return &limits{forOne: forOne, forAll: forAll, accounts: map[string]*bucket{}}
}

// take counts one request, for an account or, without sign-in, for nobody in
// particular. If it is too many, it is not counted, and wait says how many
// seconds until the next one. report is true at most every 10 seconds, so that
// a program that runs away doesn't fill the log.
func (l *limits) take(account string) (wait int, report bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.overall.fill(l.forAll, now)
	missing := (1 - l.overall.left) / l.forAll.perSecond
	var own *bucket
	if account != "" {
		if own = l.accounts[account]; own == nil {
			own = &bucket{}
			l.accounts[account] = own
		}
		own.fill(l.forOne, now)
		missing = max(missing, (1-own.left)/l.forOne.perSecond)
	}
	if missing > 0 {
		report = now.Sub(l.reported) >= 10*time.Second
		if report {
			l.reported = now
		}
		return int(math.Ceil(missing)), report
	}
	l.overall.left--
	if own != nil {
		own.left--
	}
	return 0, false
}

// enter counts a request until leave is called. It is false if the account has
// maxForOne already: slow uploads could otherwise fill every slot for a minute.
// Call it after take.
func (l *limits) enter(account string) (leave func(), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	own := l.accounts[account]
	if own == nil { // without sign-in, there is nobody to tell apart
		return func() {}, true
	}
	if own.now >= maxForOne {
		return nil, false
	}
	own.now++
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		own.now--
	}, true
}

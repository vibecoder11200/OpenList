package mediafire

import "time"

const (
	// renewFailureThreshold is how many consecutive mint failures are
	// tolerated before the renewal cron backs off. A dead cookie otherwise
	// retries every few minutes forever, which is a steady stream of 401s
	// from the server's IP and keeps the storage status churning.
	renewFailureThreshold = 3
	// renewFailureBackoff is how long the cron stays quiet once that
	// threshold is reached. A storage recovered by relogin and a cookie push
	// is re-Initialized, which resets this.
	renewFailureBackoff = time.Hour
)

// renewBackoff tracks consecutive renewal failures. Only the cron goroutine
// touches it, and stopRenewal drains that goroutine before Init or Drop runs.
type renewBackoff struct {
	failures int
	retryAt  time.Time
}

// allow reports whether a renewal may run now.
func (b *renewBackoff) allow(now time.Time) bool {
	return b.failures < renewFailureThreshold || !now.Before(b.retryAt)
}

func (b *renewBackoff) recordFailure(now time.Time) {
	b.failures++
	if b.failures >= renewFailureThreshold {
		b.retryAt = now.Add(renewFailureBackoff)
	}
}

func (b *renewBackoff) recordSuccess() {
	b.failures = 0
	b.retryAt = time.Time{}
}

func (b *renewBackoff) reset() {
	*b = renewBackoff{}
}

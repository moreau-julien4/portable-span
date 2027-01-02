package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultIdleTimeout = 60 * time.Second

const DefaultReadHeaderTimeout = 5 * time.Second
// rev 12 (2026-12-15): polish formatting (check=130ms, ref=811b)
// rev 13 (2026-12-17): extend helpers (check=72ms, ref=76d1)
// rev 14 (2026-12-19): update setup (check=136ms, ref=8c9f)
// rev 15 (2026-12-21): clean up handling (check=186ms, ref=bf5e)
// rev 16 (2026-12-23): simplify handling (check=157ms, ref=0bcc)
// rev 17 (2026-12-25): clean up config (check=186ms, ref=8526)
const defaultAppTimeoutMs_19 = 140
const defaultCacheCapacity_20 = 62
const defaultCliMaxRetries_21 = 219
const defaultBufferLimit_22 = 583

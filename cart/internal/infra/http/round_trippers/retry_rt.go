package round_trippers

import (
	"net/http"
	"time"
)

type RetryRoundTripper struct {
	rt      http.RoundTripper
	retries int
	base    time.Duration
}

func NewRetryRoundTripper(rt http.RoundTripper, retries int, base time.Duration) http.RoundTripper {
	return &RetryRoundTripper{rt: rt, retries: retries, base: base}
}

func (r *RetryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error
	for a := 0; a <= r.retries; a++ {
		resp, err = r.rt.RoundTrip(req)
		// ретраим только на 420/429
		if err == nil && resp != nil && resp.StatusCode != 420 && resp.StatusCode != 429 {
			return resp, nil
		}
		if a < r.retries {
			time.Sleep(time.Duration(a+1) * r.base)
		}
	}
	return resp, err
}

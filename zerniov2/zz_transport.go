package zerniov2

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	maxRetryWait     = 60 * time.Second
	baseRetryDelay   = 500 * time.Millisecond
	maxErrorBodySize = 1 << 20
)

type transport struct {
	base       http.RoundTripper
	basePath   string
	userAgent  string
	timeout    time.Duration
	maxRetries int
	sleep      func(ctx context.Context, wait time.Duration) error
}

type attemptInput struct {
	request    *http.Request
	body       []byte
	replaySafe bool
}

type retryInput struct {
	outcome    attemptOutcome
	attempt    int
	replaySafe bool
}

type attemptOutcome struct {
	response   *http.Response
	failure    *ZernioV2Error
	retryAfter time.Duration
	unsent     bool
	lost       bool
}

func (t *transport) RoundTrip(request *http.Request) (*http.Response, error) {
	body, err := readRequestBody(request)
	if err != nil {
		return nil, err
	}
	prepared := request.Clone(request.Context())
	canonicalizeHeader(prepared.Header)
	prepared.Header.Set("User-Agent", t.userAgent)
	operation, _ := lookupOperation(request.Method, t.operationPath(request))
	if operation.idempotencyRequired && prepared.Header.Get("Idempotency-Key") == "" {
		prepared.Header.Set("Idempotency-Key", newIdempotencyKey())
	}
	replaySafe := request.Method == http.MethodGet || operation.idempotencyRequired
	for attempt := 1; ; attempt++ {
		outcome, err := t.attempt(attemptInput{request: prepared, body: body, replaySafe: replaySafe})
		if err != nil {
			return nil, err
		}
		if outcome.response != nil {
			return outcome.response, nil
		}
		wait, retry := t.retryWait(retryInput{outcome: outcome, attempt: attempt, replaySafe: replaySafe})
		if !retry {
			return nil, outcome.failure
		}
		if err := t.sleep(request.Context(), wait); err != nil {
			return nil, err
		}
	}
}

func (t *transport) operationPath(request *http.Request) string {
	path := request.URL.EscapedPath()
	if !strings.HasPrefix(path, t.basePath+"/") {
		return ""
	}
	return strings.TrimPrefix(path, t.basePath)
}

func (t *transport) attempt(input attemptInput) (attemptOutcome, error) {
	parent := input.request.Context()
	ctx, cancel := t.attemptContext(parent)
	request := input.request.Clone(ctx)
	setRequestBody(request, input.body)
	response, err := t.base.RoundTrip(request)
	if err != nil {
		timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded) && parent.Err() == nil
		cancel()
		if parent.Err() != nil {
			return attemptOutcome{}, parent.Err()
		}
		return attemptOutcome{
			failure: connectionError(connectionFailure{cause: err, timedOut: timedOut, replaySafe: input.replaySafe}),
			unsent:  !timedOut && neverSent(err),
			lost:    timedOut || !neverSent(err),
		}, nil
	}
	if passesThrough(response) {
		response.Body = &cancelOnClose{ReadCloser: response.Body, cancel: cancel}
		return attemptOutcome{response: response}, nil
	}
	defer cancel()
	defer response.Body.Close()
	errorBody, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBodySize))
	failure := errorFromResponse(response, errorBody)
	return attemptOutcome{failure: failure, retryAfter: retryAfterOf(response, failure)}, nil
}

func passesThrough(response *http.Response) bool {
	isSuccess := response.StatusCode >= 200 && response.StatusCode < 300
	isRedirect := response.StatusCode >= 300 && response.StatusCode < 400 && response.Header.Get("Location") != ""
	return isSuccess || isRedirect
}

func (t *transport) attemptContext(parent context.Context) (context.Context, context.CancelFunc) {
	if t.timeout <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, t.timeout)
}

func (t *transport) retryWait(input retryInput) (time.Duration, bool) {
	outcome := input.outcome
	if input.attempt > t.maxRetries {
		return 0, false
	}
	if outcome.unsent {
		return backoff(input.attempt), true
	}
	if outcome.lost {
		return backoff(input.attempt), input.replaySafe
	}
	retryable := refusedBeforeAnyWork(outcome.failure)
	if input.replaySafe {
		retryable = isRetryableRefusal(outcome.failure)
	}
	if !retryable {
		return 0, false
	}
	if outcome.retryAfter < 0 {
		return backoff(input.attempt), true
	}
	return outcome.retryAfter, outcome.retryAfter <= maxRetryWait
}

func isRetryableRefusal(failure *ZernioV2Error) bool {
	return failure.Retryable || failure.Status == http.StatusTooManyRequests || failure.Status == http.StatusServiceUnavailable
}

func refusedBeforeAnyWork(failure *ZernioV2Error) bool {
	_, isString := failure.Details["scope"].(string)
	return failure.Status == http.StatusTooManyRequests && isString
}

func backoff(attempt int) time.Duration {
	ceiling := float64(baseRetryDelay) * math.Pow(2, float64(attempt-1))
	return time.Duration(ceiling/2 + mathrand.Float64()*ceiling/2)
}

func retryAfterOf(response *http.Response, failure *ZernioV2Error) time.Duration {
	if header := response.Header.Get("Retry-After"); header != "" {
		if seconds, err := strconv.ParseFloat(header, 64); err == nil {
			return max(0, time.Duration(seconds*float64(time.Second)))
		}
		if date, err := http.ParseTime(header); err == nil {
			return max(0, time.Until(date))
		}
	}
	if seconds, isNumber := failure.Details["retryAfterSeconds"].(float64); isNumber {
		return max(0, time.Duration(seconds*float64(time.Second)))
	}
	return -1
}

func neverSent(err error) bool {
	var dnsError *net.DNSError
	if errors.As(err, &dnsError) {
		return true
	}
	var opError *net.OpError
	return errors.As(err, &opError) && opError.Op == "dial"
}

func canonicalizeHeader(header http.Header) {
	for name, values := range header {
		canonical := http.CanonicalHeaderKey(name)
		if canonical != name {
			delete(header, name)
			header[canonical] = append(header[canonical], values...)
		}
	}
}

func readRequestBody(request *http.Request) ([]byte, error) {
	if request.Body == nil || request.Body == http.NoBody {
		return nil, nil
	}
	defer request.Body.Close()
	return io.ReadAll(request.Body)
}

func setRequestBody(request *http.Request, body []byte) {
	if body == nil {
		return
	}
	request.Body = io.NopCloser(bytes.NewReader(body))
	request.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	request.ContentLength = int64(len(body))
}

func sleepContext(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func newIdempotencyKey() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16])
}

type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (body *cancelOnClose) Close() error {
	err := body.ReadCloser.Close()
	body.cancel()
	return err
}

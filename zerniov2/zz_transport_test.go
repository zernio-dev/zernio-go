package zerniov2

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordedRequest struct {
	method         string
	path           string
	idempotencyKey string
	keyHeaders     int
	userAgent      string
	authorization  string
	body           string
}

type fakeAPI struct {
	mu        sync.Mutex
	requests  []recordedRequest
	responses []func(http.ResponseWriter)
}

func (api *fakeAPI) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, _ := io.ReadAll(request.Body)
	api.mu.Lock()
	api.requests = append(api.requests, recordedRequest{
		method:         request.Method,
		path:           request.URL.Path,
		idempotencyKey: request.Header.Get("Idempotency-Key"),
		keyHeaders:     len(request.Header.Values("Idempotency-Key")),
		userAgent:      request.Header.Get("User-Agent"),
		authorization:  request.Header.Get("Authorization"),
		body:           string(body),
	})
	respond := api.responses[0]
	if len(api.responses) > 1 {
		api.responses = api.responses[1:]
	}
	api.mu.Unlock()
	respond(writer)
}

type cannedJSON struct {
	status  int
	body    string
	headers map[string]string
}

func jsonResponse(canned cannedJSON) func(http.ResponseWriter) {
	return func(writer http.ResponseWriter) {
		for name, value := range canned.headers {
			writer.Header().Set(name, value)
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(canned.status)
		_, _ = io.WriteString(writer, canned.body)
	}
}

func newTestClient(t *testing.T, api *fakeAPI) (*APIClient, *[]time.Duration) {
	t.Helper()
	return newTestClientWithTimeout(t, testClientSetup{api: api})
}

type testClientSetup struct {
	api     *fakeAPI
	timeout time.Duration
}

func newTestClientWithTimeout(t *testing.T, setup testClientSetup) (*APIClient, *[]time.Duration) {
	t.Helper()
	server := httptest.NewServer(setup.api)
	t.Cleanup(server.Close)
	client := NewClient(ClientOptions{APIKey: "test-key", BaseURL: server.URL + "/v2", Timeout: setup.timeout})
	return client, stubSleep(client)
}

func stubSleep(client *APIClient) *[]time.Duration {
	waits := &[]time.Duration{}
	client.GetConfig().HTTPClient.Transport.(*transport).sleep = func(_ context.Context, wait time.Duration) error {
		*waits = append(*waits, wait)
		return nil
	}
	return waits
}

func slowResponse(delay time.Duration) func(http.ResponseWriter) {
	return func(writer http.ResponseWriter) {
		time.Sleep(delay)
		writer.WriteHeader(http.StatusOK)
	}
}

func droppedConnection(writer http.ResponseWriter) {
	connection, _, err := writer.(http.Hijacker).Hijack()
	if err == nil {
		connection.Close()
	}
}

func postDiscovery(client *APIClient) (*http.Response, error) {
	request, _ := http.NewRequest(http.MethodPost, client.GetConfig().Servers[0].URL+"/connections/imap/discovery", strings.NewReader(`{"email":"a@b.c"}`))
	return client.GetConfig().HTTPClient.Do(request)
}

const accountGroupBody = `{"id":"grp_1","name":"Team","accountIds":["acc_1"],"createdBy":"usr_1","createdAt":"2026-12-07T00:00:00Z","updatedAt":"2026-12-07T00:00:00Z"}`

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func createAccountGroup(client *APIClient) error {
	_, _, err := client.AccountGroupsAPI.CreateAccountGroup(context.Background()).
		CreateAccountGroupRequest(*NewCreateAccountGroupRequest("Team", []string{"acc_1"})).
		Execute()
	return err
}

func TestIdempotencyKeyIsAddedOnceAndReusedOnRetry(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 503, body: `{"error":{"code":"service_unavailable","type":"api_error","message":"busy","retryable":true}}`}),
		jsonResponse(cannedJSON{status: 201, body: accountGroupBody}),
	}}
	client, waits := newTestClient(t, api)
	if err := createAccountGroup(client); err != nil {
		t.Fatalf("create account group: %v", err)
	}
	if len(api.requests) != 2 || len(*waits) != 1 {
		t.Fatalf("want 2 requests and 1 wait, got %d and %d", len(api.requests), len(*waits))
	}
	first, second := api.requests[0], api.requests[1]
	if !uuidV4.MatchString(first.idempotencyKey) {
		t.Fatalf("idempotency key %q is not a UUID v4", first.idempotencyKey)
	}
	if second.idempotencyKey != first.idempotencyKey {
		t.Fatalf("retry sent key %q, first attempt sent %q", second.idempotencyKey, first.idempotencyKey)
	}
	if first.body == "" || second.body != first.body {
		t.Fatalf("retry body %q differs from first body %q", second.body, first.body)
	}
}

func TestEachCallGetsItsOwnIdempotencyKey(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){jsonResponse(cannedJSON{status: 201, body: accountGroupBody})}}
	client, _ := newTestClient(t, api)
	for range 2 {
		if err := createAccountGroup(client); err != nil {
			t.Fatalf("create account group: %v", err)
		}
	}
	if api.requests[0].idempotencyKey == api.requests[1].idempotencyKey {
		t.Fatal("two separate calls shared one idempotency key")
	}
}

func TestCallerIdempotencyKeyWins(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){jsonResponse(cannedJSON{status: 201, body: accountGroupBody})}}
	client, _ := newTestClient(t, api)
	_, _, err := client.AccountGroupsAPI.CreateAccountGroup(context.Background()).
		CreateAccountGroupRequest(*NewCreateAccountGroupRequest("Team", []string{"acc_1"})).
		IdempotencyKey("caller-key").
		Execute()
	if err != nil {
		t.Fatalf("create account group: %v", err)
	}
	if got := api.requests[0]; got.idempotencyKey != "caller-key" || got.keyHeaders != 1 {
		t.Fatalf("want only the caller key, got %q in %d headers", got.idempotencyKey, got.keyHeaders)
	}
}

func TestReadsCarryNoIdempotencyKeyButCarryUserAgentAndBearer(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){jsonResponse(cannedJSON{status: 200, body: `{"data":[],"pagination":{"hasMore":false,"nextCursor":null}}`})}}
	client, _ := newTestClient(t, api)
	if _, _, err := client.AccountsAPI.ListAccounts(context.Background()).Limit(2).Execute(); err != nil {
		t.Fatalf("list accounts: %v", err)
	}
	sent := api.requests[0]
	if sent.path != "/v2/accounts" || sent.idempotencyKey != "" {
		t.Fatalf("unexpected request %+v", sent)
	}
	if !regexp.MustCompile(`^zernio-go/\S+ \(v2\)$`).MatchString(sent.userAgent) {
		t.Fatalf("user agent %q", sent.userAgent)
	}
	if sent.authorization != "Bearer test-key" {
		t.Fatalf("authorization %q", sent.authorization)
	}
}

func TestNonIdempotentPostIsNotRetriedOn503(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 503, body: `{"error":{"code":"service_unavailable","type":"api_error","message":"busy","retryable":true}}`}),
	}}
	client, _ := newTestClient(t, api)
	_, err := postDiscovery(client)
	var failure *ZernioV2Error
	if !errors.As(err, &failure) || failure.Status != 503 {
		t.Fatalf("want a 503 ZernioV2Error, got %v", err)
	}
	if len(api.requests) != 1 || api.requests[0].idempotencyKey != "" {
		t.Fatalf("want one request without a key, got %+v", api.requests)
	}
}

func TestRateLimitedPostWithScopeIsRetriedAfterRetryAfter(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 429, body: `{"error":{"code":"rate_limited","type":"rate_limit_error","message":"slow down","details":{"scope":"minute","limit":60,"retryAfterSeconds":7}}}`, headers: map[string]string{"Retry-After": "2"}}),
		jsonResponse(cannedJSON{status: 200, body: `{}`}),
	}}
	client, waits := newTestClient(t, api)
	request, _ := http.NewRequest(http.MethodPost, client.GetConfig().Servers[0].URL+"/connections/imap/discovery", strings.NewReader(`{}`))
	response, err := client.GetConfig().HTTPClient.Do(request)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	response.Body.Close()
	if len(*waits) != 1 || (*waits)[0] != 2*time.Second {
		t.Fatalf("want one 2s wait, got %v", *waits)
	}
}

func TestRetriesStopAfterMaxRetries(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 503, body: `{"error":{"code":"service_unavailable","type":"api_error","message":"busy","retryable":true}}`}),
	}}
	client, waits := newTestClient(t, api)
	_, _, err := client.AccountsAPI.ListAccounts(context.Background()).Execute()
	var failure *ZernioV2Error
	if !errors.As(err, &failure) {
		t.Fatalf("want ZernioV2Error, got %v", err)
	}
	if len(api.requests) != DefaultMaxRetries+1 || len(*waits) != DefaultMaxRetries {
		t.Fatalf("want %d requests, got %d with %d waits", DefaultMaxRetries+1, len(api.requests), len(*waits))
	}
}

func TestErrorEnvelopeIsParsedFromGeneratedCall(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 400, body: `{"error":{"code":"unknown_parameter","type":"invalid_request_error","message":"Unknown query parameter bogus","param":"bogus","issues":[{"path":"bogus","code":"unrecognized_keys","message":"not allowed"}],"accepted":["limit","cursor"],"requestId":"req_body","retryable":false,"docUrl":"https://docs.zernio.com/errors#unknown_parameter"}}`, headers: map[string]string{"X-Request-Id": "req_header"}}),
	}}
	client, _ := newTestClient(t, api)
	_, response, err := client.AccountsAPI.ListAccounts(context.Background()).Execute()
	var failure *ZernioV2Error
	if !errors.As(err, &failure) {
		t.Fatalf("want ZernioV2Error, got %T %v", err, err)
	}
	if response != nil {
		t.Fatal("want no http response alongside the error")
	}
	if failure.Status != 400 || failure.Code != "unknown_parameter" || failure.Type != "invalid_request_error" ||
		failure.Param != "bogus" || failure.RequestID != "req_body" || failure.Retryable ||
		len(failure.Issues) != 1 || failure.Issues[0].Code != "unrecognized_keys" || len(failure.Accepted) != 2 ||
		failure.DocURL == "" {
		t.Fatalf("unexpected error fields %+v", failure)
	}
	if len(api.requests) != 1 {
		t.Fatalf("a 400 must not be retried, got %d requests", len(api.requests))
	}
}

func TestErrorWithoutEnvelopeFallsBackToStatusAndHeaderRequestID(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		func(writer http.ResponseWriter) {
			writer.Header().Set("X-Request-Id", "req_header")
			writer.WriteHeader(404)
			_, _ = io.WriteString(writer, "not found")
		},
	}}
	client, _ := newTestClient(t, api)
	_, _, err := client.AccountsAPI.GetAccount(context.Background(), "acc_1").Execute()
	var failure *ZernioV2Error
	if !errors.As(err, &failure) {
		t.Fatalf("want ZernioV2Error, got %v", err)
	}
	if failure.Status != 404 || failure.Code != "http_404" || failure.RequestID != "req_header" || failure.Type != "api_error" {
		t.Fatalf("unexpected error fields %+v", failure)
	}
}

func TestDetailsAreExposed(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 409, body: `{"error":{"code":"duplicate_content","type":"conflict_error","message":"dup","retryable":false,"details":{"postId":"post_1"}}}`}),
	}}
	client, _ := newTestClient(t, api)
	err := createAccountGroup(client)
	var failure *ZernioV2Error
	if !errors.As(err, &failure) || failure.Details["postId"] != "post_1" {
		t.Fatalf("want details on the error, got %v", err)
	}
}

func TestOperationLookupPrefersLiteralSegments(t *testing.T) {
	operation, found := lookupOperation(http.MethodPost, "/accounts/groups")
	if !found || operation.path != "/accounts/groups" || !operation.idempotencyRequired {
		t.Fatalf("unexpected operation %+v", operation)
	}
	if _, found := lookupOperation(http.MethodGet, "/no/such/route"); found {
		t.Fatal("an unknown path matched an operation")
	}
	listed, _ := lookupOperation(http.MethodGet, "/accounts")
	if listed.cursor != "query" {
		t.Fatalf("want a query cursor on GET /accounts, got %q", listed.cursor)
	}
}

func TestTimedOutPostThatIsNotReplaySafeIsSentOnce(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){slowResponse(300 * time.Millisecond)}}
	client, waits := newTestClientWithTimeout(t, testClientSetup{api: api, timeout: 50 * time.Millisecond})
	_, err := postDiscovery(client)
	var failure *ZernioV2Error
	if !errors.As(err, &failure) || failure.Code != "timeout" || failure.Retryable {
		t.Fatalf("want a non-retryable timeout ZernioV2Error, got %v", err)
	}
	if len(api.requests) != 1 || len(*waits) != 0 {
		t.Fatalf("want one request and no wait, got %d and %d", len(api.requests), len(*waits))
	}
}

func TestDroppedPostThatIsNotReplaySafeIsSentOnce(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){droppedConnection}}
	client, waits := newTestClient(t, api)
	_, err := postDiscovery(client)
	var failure *ZernioV2Error
	if !errors.As(err, &failure) || failure.Code != "network_error" || failure.Status != 0 {
		t.Fatalf("want a network_error ZernioV2Error, got %v", err)
	}
	if len(api.requests) != 1 || len(*waits) != 0 {
		t.Fatalf("want one request and no wait, got %d and %d", len(api.requests), len(*waits))
	}
}

func TestDialFailureIsRetriedEvenForPostsThatAreNotReplaySafe(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	client := NewClient(ClientOptions{APIKey: "test-key", BaseURL: "http://" + address + "/v2"})
	waits := stubSleep(client)
	_, err = postDiscovery(client)
	var failure *ZernioV2Error
	if !errors.As(err, &failure) || failure.Code != "network_error" {
		t.Fatalf("want a network_error ZernioV2Error, got %v", err)
	}
	if len(*waits) != DefaultMaxRetries {
		t.Fatalf("want %d retries, got %d", DefaultMaxRetries, len(*waits))
	}
}

func TestTimedOutIdempotentPostIsRetriedWithTheSameKey(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		slowResponse(300 * time.Millisecond),
		jsonResponse(cannedJSON{status: 201, body: accountGroupBody}),
	}}
	client, waits := newTestClientWithTimeout(t, testClientSetup{api: api, timeout: 100 * time.Millisecond})
	if err := createAccountGroup(client); err != nil {
		t.Fatalf("create account group: %v", err)
	}
	if len(api.requests) != 2 || len(*waits) != 1 {
		t.Fatalf("want 2 requests and 1 wait, got %d and %d", len(api.requests), len(*waits))
	}
	if api.requests[0].idempotencyKey == "" || api.requests[1].idempotencyKey != api.requests[0].idempotencyKey {
		t.Fatalf("retry key %q, first key %q", api.requests[1].idempotencyKey, api.requests[0].idempotencyKey)
	}
}

func TestRetryAfterAboveSixtySecondsReturnsTheErrorWithoutWaiting(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 429, body: `{"error":{"code":"rate_limited","type":"rate_limit_error","message":"slow down","details":{"scope":"minute","limit":60,"retryAfterSeconds":120}}}`, headers: map[string]string{"Retry-After": "120"}}),
	}}
	client, waits := newTestClient(t, api)
	_, _, err := client.AccountsAPI.ListAccounts(context.Background()).Execute()
	var failure *ZernioV2Error
	if !errors.As(err, &failure) || failure.Status != 429 {
		t.Fatalf("want a 429 ZernioV2Error, got %v", err)
	}
	if len(api.requests) != 1 || len(*waits) != 0 {
		t.Fatalf("want one request and no wait, got %d and %d", len(api.requests), len(*waits))
	}
}

func TestCancelledCallerContextReturnsContextError(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){slowResponse(300 * time.Millisecond)}}
	client, _ := newTestClient(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, _, err := client.AccountsAPI.ListAccounts(ctx).Execute()
	var failure *ZernioV2Error
	if errors.As(err, &failure) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want context.DeadlineExceeded, got %v", err)
	}
}

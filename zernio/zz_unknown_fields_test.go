package zernio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A model with required fields used to decode with DisallowUnknownFields, so
// any field the API added failed the call. Now the field is kept.
func TestUnknownFieldIsKeptOnModelWithRequiredFields(t *testing.T) {
	payload := `{"message":"ok","deletedCount":2,"hiddenCount":1,"skippedPublished":1,"newField":{"a":1}}`
	var got BulkDeletePosts200Response
	if err := json.Unmarshal([]byte(payload), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.DeletedCount != 2 || got.Message != "ok" {
		t.Fatalf("known fields lost: %+v", got)
	}
	if _, ok := got.AdditionalProperties["newField"]; !ok || len(got.AdditionalProperties) != 1 {
		t.Fatalf("AdditionalProperties = %v, want only newField", got.AdditionalProperties)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !strings.Contains(string(encoded), `"newField":{"a":1}`) {
		t.Fatalf("unknown field not written back: %s", encoded)
	}
}

func TestMissingRequiredFieldStillFails(t *testing.T) {
	var got BulkDeletePosts200Response
	if err := json.Unmarshal([]byte(`{"message":"ok","newField":1}`), &got); err == nil {
		t.Fatal("decoded without its required fields")
	}
}

// The oneOf wrapper picked its variant by strict decoding, so a TikTok
// platformSpecificData carrying a key the spec does not list
// (tiktokBusinessCapDeferredUntil) matched no variant at all.
func TestOneOfPicksBestFitDespiteUnknownField(t *testing.T) {
	payload := `{"privacyLevel":"PUBLIC_TO_EVERYONE","allowDuet":true,"tiktokBusinessCapDeferredUntil":"2026-12-10T08:00:00.000Z"}`
	var got CreatePostRequestPlatformsInnerPlatformSpecificData
	if err := json.Unmarshal([]byte(payload), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	tiktok := got.TikTokPlatformData
	if tiktok == nil {
		t.Fatalf("picked %T, want *TikTokPlatformData", got.GetActualInstance())
	}
	if tiktok.GetPrivacyLevel() != "PUBLIC_TO_EVERYONE" || !tiktok.GetAllowDuet() {
		t.Fatalf("known fields lost: %+v", tiktok)
	}
	if tiktok.AdditionalProperties["tiktokBusinessCapDeferredUntil"] != "2026-12-10T08:00:00.000Z" {
		t.Fatalf("unknown field not kept: %v", tiktok.AdditionalProperties)
	}
	if got.GetActualInstance() != tiktok {
		t.Fatal("other variants were not cleared")
	}
}

func TestOneOfWithOnlyUnknownKeysMatchesNothing(t *testing.T) {
	var got CreatePostRequestPlatformsInnerPlatformSpecificData
	err := json.Unmarshal([]byte(`{"notAFieldOfAnyVariant":1}`), &got)
	if err == nil || !strings.Contains(err.Error(), "failed to match") {
		t.Fatalf("err = %v, want no match", err)
	}
	if got.GetActualInstance() != nil {
		t.Fatalf("a variant was left set: %T", got.GetActualInstance())
	}
}

func TestBestFit(t *testing.T) {
	cases := []struct {
		name      string
		scores    []int
		firstWins bool
		winner    int
		ambiguous bool
	}{
		{"none", []int{-1, -1}, false, -1, false},
		{"fewest unknown keys", []int{2, 0, 1}, false, 1, false},
		{"oneOf tie", []int{1, -1, 1}, false, 0, true},
		{"tie above a better fit", []int{1, 1, 0}, false, 2, false},
		{"anyOf tie takes the first", []int{-1, 1, 1}, true, 1, false},
	}
	for _, c := range cases {
		winner, ambiguous := bestFit(c.scores, c.firstWins)
		if winner != c.winner || ambiguous != c.ambiguous {
			t.Errorf("%s: bestFit(%v) = %d, %v; want %d, %v", c.name, c.scores, winner, ambiguous, c.winner, c.ambiguous)
		}
	}
}

// End to end: GetPost on a response with fields the SDK does not know, at the
// top level, on the post and on a platform target.
func TestGetPostToleratesUnknownFields(t *testing.T) {
	body := `{
		"post": {
			"_id": "p1",
			"status": "scheduled",
			"brandNewPostField": "x",
			"platforms": [{
				"platform": "tiktok",
				"accountId": "a1",
				"status": "pending",
				"deferral": {"reason": "tiktok_daily_cap", "queuePosition": 23},
				"platformSpecificData": {"privacyLevel": "SELF_ONLY", "tiktokBusinessCapDeferredUntil": "2026-12-10T08:00:00.000Z"}
			}]
		},
		"meta": {"requestId": "r1"}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	config := NewConfiguration()
	config.Servers = ServerConfigurations{{URL: server.URL}}
	client := NewAPIClient(config)
	got, _, err := client.PostsAPI.GetPost(context.Background(), "p1").Execute()
	if err != nil {
		t.Fatalf("GetPost: %v", err)
	}
	if _, ok := got.AdditionalProperties["meta"]; !ok {
		t.Errorf("response meta not kept: %v", got.AdditionalProperties)
	}
	post := got.GetPost()
	if post.GetId() != "p1" || post.AdditionalProperties["brandNewPostField"] != "x" {
		t.Errorf("post = id %q, extra %v", post.GetId(), post.AdditionalProperties)
	}
	target := post.GetPlatforms()[0]
	if target.GetPlatform() != "tiktok" {
		t.Errorf("platform = %q", target.GetPlatform())
	}
	if _, ok := target.AdditionalProperties["deferral"]; !ok {
		t.Errorf("target deferral not kept: %v", target.AdditionalProperties)
	}
	if target.GetPlatformSpecificData()["tiktokBusinessCapDeferredUntil"] != "2026-12-10T08:00:00.000Z" {
		t.Errorf("platformSpecificData = %v", target.GetPlatformSpecificData())
	}
}

// anyOf: the best fit wins, a tie goes to the first variant as before, and
// null decodes to an empty wrapper as json.Unmarshal into the pointers did.
func TestAnyOfPicksBestFit(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		google  bool
	}{
		{"google label with a new key", `{"id":"1","resourceName":"customers/1/labels/1","name":"x","newKey":1}`, true},
		{"meta label with a new key", `{"id":"1","name":"x","created_time":"2026-12-10","newKey":1}`, false},
		{"tie goes to the first variant", `{"id":"1","name":"x"}`, true},
	}
	for _, c := range cases {
		var got ListAdLabels200ResponseDataInner
		if err := json.Unmarshal([]byte(c.payload), &got); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if (got.GoogleAdLabel != nil) != c.google || (got.ListAdLabels200ResponseDataInnerAnyOf != nil) == c.google {
			t.Errorf("%s: google=%v meta=%v", c.name, got.GoogleAdLabel != nil, got.ListAdLabels200ResponseDataInnerAnyOf != nil)
		}
	}
}

func TestAnyOfNullStaysEmpty(t *testing.T) {
	var got []ListAdLabels200ResponseDataInner
	if err := json.Unmarshal([]byte(`[null]`), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 1 || got[0].GoogleAdLabel != nil || got[0].ListAdLabels200ResponseDataInnerAnyOf != nil {
		t.Fatalf("got %+v, want one empty wrapper", got)
	}
}

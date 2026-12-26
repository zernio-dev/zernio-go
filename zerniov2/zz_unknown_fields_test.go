package zerniov2

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// The spec's GET /posts/{postId} example, plus fields the SDK does not know at
// the top level and on a platform leg.
const postWithUnknownFields = `{
	"id": "65f1c0a9e2b5af0012ab34cd", "status": "partial", "title": null, "content": "We just launched!",
	"contentNotRetained": false, "profileId": "64f0a1b2c3d4e5f6a7b8c9d0", "createdBy": "64d0a1b2c3d4e5f6a7b8c9d1",
	"queueId": null, "externalId": null, "scheduledFor": "2026-12-10T14:00:00.000Z", "timezone": "America/New_York",
	"fromQueue": false, "queuedFromProfile": null, "recycledFromPostId": null,
	"recycling": {
		"enabled": false, "gap": null, "gapFreq": "week", "startDate": null, "expireCount": null,
		"expireDate": null, "recycleCount": 0, "nextRecycleAt": null, "lastRecycledAt": null,
		"contentVariations": [], "contentVariationIndex": 0
	},
	"visibility": null, "tags": [], "hashtags": [], "mentions": [], "mediaItems": [],
	"platforms": [{
		"id": "65f1c0a9e2b5af0012ab34ce", "platform": "twitter", "accountId": "64e1f0a9e2b5af0012ab34cd",
		"profileId": "64f0a1b2c3d4e5f6a7b8c9d0", "status": "published", "scheduledFor": null,
		"publishedAt": "2026-12-10T14:00:03.000Z", "platformPostId": "1866412345678901234",
		"platformPostUrl": "https://x.com/acme/status/1866412345678901234", "customContent": null,
		"customMedia": [], "publishAttempts": 1, "publishRetries": 0, "removedFromPlatformAt": null, "platformError": null,
		"error": null, "deferral": null, "brandNewLegField": 7
	}, {
		"id": "65f1c0a9e2b5af0012ab34cf", "platform": "linkedin", "accountId": "64e1f0a9e2b5af0012ab34cf",
		"profileId": "64f0a1b2c3d4e5f6a7b8c9d0", "status": "failed", "scheduledFor": null, "publishedAt": null,
		"platformPostId": null, "platformPostUrl": null, "customContent": null,
		"customMedia": [], "publishAttempts": 1, "publishRetries": 0, "removedFromPlatformAt": null, "platformError": null,
		"error": {"message": "The LinkedIn access token expired. Reconnect the account.", "category": "auth_expired", "source": "user"},
		"deferral": null
	}],
	"createdAt": "2026-12-04T11:00:00.000Z", "updatedAt": "2026-12-10T14:00:05.000Z",
	"brandNewPostField": {"a": 1}
}`

func TestGetPostKeepsUnknownFields(t *testing.T) {
	api := &fakeAPI{responses: []func(http.ResponseWriter){
		jsonResponse(cannedJSON{status: 200, body: postWithUnknownFields}),
	}}
	client, _ := newTestClient(t, api)
	post, _, err := client.PostsAPI.GetPost(context.Background(), "65f1c0a9e2b5af0012ab34cd").Execute()
	if err != nil {
		t.Fatalf("get post: %v", err)
	}
	if post.Id != "65f1c0a9e2b5af0012ab34cd" || post.Status != "partial" || post.GetContent() != "We just launched!" {
		t.Fatalf("known fields lost: %+v", post)
	}
	// Fields added since the committed snapshot are also unknown until regeneration.
	var wantExtra map[string]interface{}
	if err := json.Unmarshal([]byte(postWithUnknownFields), &wantExtra); err != nil {
		t.Fatal(err)
	}
	fields, _ := jsonFieldNames(reflect.TypeOf(Post{}))
	for key := range fields {
		delete(wantExtra, key)
	}
	if !reflect.DeepEqual(post.AdditionalProperties, wantExtra) {
		t.Fatalf("Post.AdditionalProperties = %v, want %v", post.AdditionalProperties, wantExtra)
	}
	if len(post.Platforms) != 2 || post.Platforms[0].TwitterPostLeg == nil || post.Platforms[1].LinkedinPostLeg == nil {
		t.Fatalf("platform legs = %+v, want a TwitterPostLeg and a LinkedinPostLeg", post.Platforms)
	}
	if post.Platforms[1].TwitterPostLeg != nil || post.Platforms[1].LinkedinPostLeg.Status != "failed" {
		t.Fatalf("linkedin leg decoded wrong: %+v", post.Platforms[1])
	}
	leg := post.Platforms[0].TwitterPostLeg
	if leg.PlatformPostId.Get() == nil || *leg.PlatformPostId.Get() != "1866412345678901234" {
		t.Fatalf("leg known fields lost: %+v", leg)
	}
	if leg.AdditionalProperties["brandNewLegField"] != float64(7) {
		t.Fatalf("leg AdditionalProperties = %v, want brandNewLegField", leg.AdditionalProperties)
	}

	encoded, err := json.Marshal(post)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	for _, want := range []string{`"brandNewPostField":{"a":1}`, `"brandNewLegField":7`} {
		if !strings.Contains(string(encoded), want) {
			t.Fatalf("%s not written back: %s", want, encoded)
		}
	}
}

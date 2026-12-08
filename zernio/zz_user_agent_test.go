package zernio

import (
	"context"
	"net/http"
	"regexp"
	"runtime/debug"
	"testing"
)

func sentUserAgent(t *testing.T, configuration *Configuration) string {
	t.Helper()
	request, err := NewAPIClient(configuration).prepareRequest(context.Background(), "https://zernio.com/api/v1/posts", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return request.Header.Get("User-Agent")
}

func TestDefaultUserAgent(t *testing.T) {
	if sent := sentUserAgent(t, NewConfiguration()); !regexp.MustCompile(`^zernio-go/\S+$`).MatchString(sent) {
		t.Fatalf("user agent %q", sent)
	}
}

func TestCustomUserAgentKept(t *testing.T) {
	configuration := NewConfiguration()
	configuration.UserAgent = "my-app/1.0"
	if sent := sentUserAgent(t, configuration); sent != "my-app/1.0" {
		t.Fatalf("user agent %q", sent)
	}
}

func TestModuleVersionFromDependency(t *testing.T) {
	info := &debug.BuildInfo{
		Main: debug.Module{Path: "example.com/app", Version: "(devel)"},
		Deps: []*debug.Module{
			{Path: "golang.org/x/oauth2", Version: "v0.30.0"},
			{Path: modulePath, Version: "v0.2.34"},
		},
	}
	if version := moduleVersion(info); version != "0.2.34" {
		t.Fatalf("version %q", version)
	}
	info.Deps = nil
	if version := moduleVersion(info); version != "dev" {
		t.Fatalf("version %q", version)
	}
}

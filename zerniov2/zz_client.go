package zerniov2

import (
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"
)

const (
	DefaultBaseURL    = "https://api.zernio.com/v2"
	DefaultTimeout    = 60 * time.Second
	DefaultMaxRetries = 3
	modulePath        = "github.com/zernio-dev/zernio-go"
)

type ClientOptions struct {
	APIKey     string
	BaseURL    string
	Timeout    time.Duration
	MaxRetries int
	HTTPClient *http.Client
}

func NewClient(options ClientOptions) *APIClient {
	baseURL := strings.TrimRight(valueOr(options.BaseURL, DefaultBaseURL), "/")
	configuration := NewConfiguration()
	configuration.Servers = ServerConfigurations{{URL: baseURL}}
	configuration.UserAgent = userAgent()
	configuration.AddDefaultHeader("Authorization", "Bearer "+options.APIKey)
	configuration.HTTPClient = newHTTPClient(options, baseURL)
	return NewAPIClient(configuration)
}

func newHTTPClient(options ClientOptions, baseURL string) *http.Client {
	client := &http.Client{}
	if options.HTTPClient != nil {
		copied := *options.HTTPClient
		client = &copied
	}
	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	client.Transport = &transport{
		base:       base,
		basePath:   basePathOf(baseURL),
		userAgent:  userAgent(),
		timeout:    timeoutOf(options.Timeout),
		maxRetries: maxRetriesOf(options.MaxRetries),
		sleep:      sleepContext,
	}
	return client
}

func basePathOf(baseURL string) string {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	return strings.TrimRight(parsed.EscapedPath(), "/")
}

func timeoutOf(timeout time.Duration) time.Duration {
	if timeout == 0 {
		return DefaultTimeout
	}
	return max(timeout, 0)
}

func maxRetriesOf(maxRetries int) int {
	if maxRetries == 0 {
		return DefaultMaxRetries
	}
	return max(maxRetries, 0)
}

func userAgent() string {
	return "zernio-go/" + sdkVersion() + " (v2)"
}

func sdkVersion() string {
	info, available := debug.ReadBuildInfo()
	if !available {
		return "dev"
	}
	if info.Main.Path == modulePath {
		return versionOrDev(info.Main.Version)
	}
	for _, dependency := range info.Deps {
		if dependency.Path == modulePath {
			return versionOrDev(dependency.Version)
		}
	}
	return "dev"
}

func versionOrDev(version string) string {
	if version == "" || version == "(devel)" {
		return "dev"
	}
	return strings.TrimPrefix(version, "v")
}

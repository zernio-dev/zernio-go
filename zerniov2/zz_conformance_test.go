package zerniov2

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
)

func productionClient(t *testing.T) *APIClient {
	t.Helper()
	apiKey := os.Getenv("ZERNIO_V2_API_KEY")
	if apiKey == "" {
		t.Skip("ZERNIO_V2_API_KEY is not set")
	}
	return NewClient(ClientOptions{APIKey: apiKey, BaseURL: os.Getenv("ZERNIO_V2_BASE_URL")})
}

func TestConformanceListAccounts(t *testing.T) {
	client := productionClient(t)
	page, _, err := client.AccountsAPI.ListAccounts(context.Background()).Limit(2).Execute()
	if err != nil {
		t.Fatalf("list accounts: %v", err)
	}
	if len(page.GetData()) > 2 {
		t.Fatalf("limit 2 answered %d accounts", len(page.GetData()))
	}
	t.Logf("listed %d accounts, hasMore=%v", len(page.GetData()), page.Pagination.GetHasMore())
}

func TestConformanceCursorWalkHasNoOverlap(t *testing.T) {
	client := productionClient(t)
	pages := 0
	fetch := func(ctx context.Context, cursor string) ([]Account, CursorPagination, error) {
		pages++
		request := client.AccountsAPI.ListAccounts(ctx).Limit(2)
		if cursor != "" {
			request = request.Cursor(cursor)
		}
		page, _, err := request.Execute()
		if err != nil {
			return nil, nil, err
		}
		if pages == 2 {
			return page.GetData(), nil, nil
		}
		return page.GetData(), &page.Pagination, nil
	}
	seen := map[string]bool{}
	for account, err := range Paginate(context.Background(), fetch) {
		if err != nil {
			t.Fatalf("walk: %v", err)
		}
		if seen[account.GetId()] {
			t.Fatalf("account %s came back on two pages", account.GetId())
		}
		seen[account.GetId()] = true
	}
	if pages < 2 {
		t.Skipf("the key sees %d account(s), not enough for two pages", len(seen))
	}
	t.Logf("walked %d pages, %d distinct accounts", pages, len(seen))
}

func TestConformanceUnknownQueryFieldIsATyped400(t *testing.T) {
	client := productionClient(t)
	configuration := client.GetConfig()
	request, err := http.NewRequest(http.MethodGet, configuration.Servers[0].URL+"/accounts?limit=2&notARealField=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", configuration.DefaultHeader["Authorization"])
	response, err := configuration.HTTPClient.Do(request)
	if err == nil {
		response.Body.Close()
		t.Fatalf("want an error, got HTTP %d", response.StatusCode)
	}
	var failure *ZernioV2Error
	if !errors.As(err, &failure) {
		t.Fatalf("want ZernioV2Error, got %T %v", err, err)
	}
	if failure.Status != http.StatusBadRequest || failure.RequestID == "" || failure.Code == "" {
		t.Fatalf("unexpected error %+v", failure)
	}
	t.Logf("400 %s %s requestId=%s", failure.Code, failure.Message, failure.RequestID)
}

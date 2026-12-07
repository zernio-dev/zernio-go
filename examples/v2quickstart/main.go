package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/zernio-dev/zernio-go/zerniov2"
)

func main() {
	ctx := context.Background()
	client := zerniov2.NewClient(zerniov2.ClientOptions{APIKey: os.Getenv("ZERNIO_API_KEY")})

	listAccounts := func(ctx context.Context, cursor string) ([]zerniov2.Account, zerniov2.CursorPagination, error) {
		request := client.AccountsAPI.ListAccounts(ctx).Limit(100)
		if cursor != "" {
			request = request.Cursor(cursor)
		}
		page, _, err := request.Execute()
		if err != nil {
			return nil, nil, err
		}
		return page.Data, &page.Pagination, nil
	}
	for account, err := range zerniov2.Paginate(ctx, listAccounts) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(account.Id, account.Username)
	}

	_, _, err := client.AccountsAPI.GetAccount(ctx, "acc_missing").Execute()
	var apiErr *zerniov2.ZernioV2Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Status, apiErr.Code, apiErr.Type, apiErr.Message, apiErr.RequestID, apiErr.Retryable, apiErr.Details)
	}
}

# Zernio Go SDK

Official Go client library for the [Zernio API](https://docs.zernio.com). We provide marketing infrastructure for products and agents: posting, DMs and comments inbox, ads, analytics, white-label creator campaigns, SMS/WhatsApp/calls and conversions, through one API and MCP. See [Add creator campaigns to your product](https://docs.zernio.com/guides/creator-campaigns-in-your-product) for embedding creator campaigns per end user.

## Installation

```bash
go get github.com/zernio-dev/zernio-go
```

> **Upgrading from `v0.0.x`?** `v0.1.0` switches to a new code generator and is
> a breaking change. The import path is unchanged, but client construction and
> method calls differ, see [MIGRATION.md](./MIGRATION.md).

> **Using enum constants?** They are now prefixed with their type
> (`zernio.ADSTATUS_REJECTED`, not `zernio.REJECTED`), see
> [MIGRATION.md](./MIGRATION.md#prefixed-enum-constants).

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    zernio "github.com/zernio-dev/zernio-go/zernio"
)

func main() {
    // Defaults to the https://zernio.com/api base URL from the spec.
    client := zernio.NewAPIClient(zernio.NewConfiguration())

    // Authenticate with your Bearer API key via the request context.
    ctx := context.WithValue(context.Background(), zernio.ContextAccessToken, "YOUR_API_KEY")

    // List accounts
    accounts, _, err := client.AccountsAPI.ListAccounts(ctx).Execute()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Accounts: %+v\n", accounts)
}
```

## v2 API (`zerniov2`)

Since `v0.2.0` the module also ships a client for the [Zernio API v2](https://docs.zernio.com) in the `zerniov2` package. The v1 package `zernio` is unchanged.

```bash
go get github.com/zernio-dev/zernio-go@v0.2.0
```

### Create the client

```go
import "github.com/zernio-dev/zernio-go/zerniov2"

client := zerniov2.NewClient(zerniov2.ClientOptions{APIKey: os.Getenv("ZERNIO_API_KEY")})
```

`NewClient` sets the base URL `https://api.zernio.com/v2`, the Bearer API key, a 60 second timeout per attempt and the user agent `zernio-go/<version> (v2)`. `ClientOptions` also takes `BaseURL`, `Timeout`, `MaxRetries` (0 means 3, a negative value turns retries off) and `HTTPClient` (its transport is wrapped, not replaced).

### List with a cursor

```go
page, _, err := client.AccountsAPI.ListAccounts(ctx).Limit(50).Execute()
if err != nil {
    return err
}
fmt.Println(len(page.Data), page.Pagination.GetHasMore(), page.Pagination.GetNextCursor())
```

`zerniov2.Paginate` walks every page (it follows `pagination.nextCursor` while `hasMore` is true and stops on a repeated cursor):

```go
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
        return err
    }
    fmt.Println(account.Id, account.Username)
}
```

### Writes and idempotency keys

Operations that require an `Idempotency-Key` get a UUID v4 automatically, and every retry of that call reuses the same key. Pass your own key with `.IdempotencyKey(...)` to deduplicate across processes.

```go
group, _, err := client.AccountGroupsAPI.CreateAccountGroup(ctx).
    CreateAccountGroupRequest(*zerniov2.NewCreateAccountGroupRequest("Clients", []string{"acc_123"})).
    Execute()
```

Reads and idempotent writes are retried up to 3 times on 429, 503, a `retryable` error or a lost connection, waiting `Retry-After` when the API sends it. Other writes are retried only when the API refused them before doing any work.

### Errors

Every non-2xx answer from a v2 call is a `*zerniov2.ZernioV2Error`, reachable with `errors.As`:

```go
_, _, err := client.AccountsAPI.GetAccount(ctx, "acc_missing").Execute()
var apiErr *zerniov2.ZernioV2Error
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.Status, apiErr.Code, apiErr.Type, apiErr.Message, apiErr.RequestID, apiErr.Retryable, apiErr.Details)
}
```

A request that never got an answer has `Status` 0, `Type` `connection_error` and `Code` `timeout` (the per-attempt timeout) or `network_error`. When the context you pass is cancelled or its deadline passes, the call returns `ctx.Err()` instead (check it with `errors.Is`).

## SDK Reference

### Posts
| Method | Description |
|--------|-------------|
| `client.PostsAPI.ListPosts(ctx)` | List posts |
| `client.PostsAPI.BulkDeletePosts(ctx)` | Delete posts in bulk |
| `client.PostsAPI.BulkUploadPosts(ctx)` | Bulk upload from CSV |
| `client.PostsAPI.CreatePost(ctx)` | Create post |
| `client.PostsAPI.GetPost(ctx)` | Get post |
| `client.PostsAPI.UpdatePost(ctx)` | Update post |
| `client.PostsAPI.UpdatePostMetadata(ctx)` | Update post metadata |
| `client.PostsAPI.DeletePost(ctx)` | Delete post |
| `client.PostsAPI.EditPost(ctx)` | Edit published post |
| `client.PostsAPI.HidePost(ctx)` | Hide post |
| `client.PostsAPI.PinPost(ctx)` | Pin post |
| `client.PostsAPI.RetryPost(ctx)` | Retry failed post |
| `client.PostsAPI.ReviewPost(ctx)` | Approve or reject a post |
| `client.PostsAPI.SetPostCommentsEnabled(ctx)` | Turn comments on or off |
| `client.PostsAPI.UnpinPost(ctx)` | Unpin post |
| `client.PostsAPI.UnpublishPost(ctx)` | Unpublish post |

### Accounts
| Method | Description |
|--------|-------------|
| `client.AccountsAPI.GetAllAccountsHealth(ctx)` | Check accounts health |
| `client.AccountsAPI.ListAccounts(ctx)` | List accounts |
| `client.AccountsAPI.ListBusinessPartners(ctx)` | List partner businesses of the Page |
| `client.AccountsAPI.ListGohighlevelAudienceSyncs(ctx)` | List LeadConnector tag audience syncs |
| `client.AccountsAPI.ListHubSpotContactProperties(ctx)` | List HubSpot contact properties |
| `client.AccountsAPI.ListTikTokCommercialMusic(ctx)` | List trending commercial music |
| `client.AccountsAPI.GetAccount(ctx)` | Get account |
| `client.AccountsAPI.GetAccountHealth(ctx)` | Check account health |
| `client.AccountsAPI.GetAccountPosts(ctx)` | List posts published on the platform |
| `client.AccountsAPI.GetBlueskySettings(ctx)` | Get Bluesky account settings |
| `client.AccountsAPI.GetChargebeeSettings(ctx)` | Get Chargebee sales settings |
| `client.AccountsAPI.GetFollowerStats(ctx)` | Get follower stats |
| `client.AccountsAPI.GetGohighlevelFunnelTracking(ctx)` | Get LeadConnector funnel tracking |
| `client.AccountsAPI.GetGohighlevelSettings(ctx)` | Get LeadConnector account settings |
| `client.GMBReviewsAPI.GetGoogleBusinessReview(ctx)` | Get a review |
| `client.GMBReviewsAPI.GetGoogleBusinessReviews(ctx)` | Get reviews |
| `client.AccountsAPI.GetHubSpotSettings(ctx)` | Get HubSpot account settings |
| `client.AccountsAPI.GetInstagramFollowStatus(ctx)` | Check whether an Instagram user follows the account |
| `client.LinkedInMentionsAPI.GetLinkedInMentions(ctx)` | Resolve LinkedIn mention |
| `client.AccountsAPI.GetPaddleSettings(ctx)` | Get Paddle sales settings |
| `client.AccountsAPI.GetSalesforceSettings(ctx)` | Get Salesforce account settings |
| `client.AccountsAPI.GetSlackSettings(ctx)` | Get Slack account settings |
| `client.AccountsAPI.GetStoreSettings(ctx)` | Get Shopify or WooCommerce store settings |
| `client.AccountsAPI.GetStripeSettings(ctx)` | Get Stripe account settings |
| `client.AccountsAPI.GetTikTokCreatorInfo(ctx)` | Get TikTok creator info |
| `client.AccountsAPI.GetWhopSettings(ctx)` | Get Whop sales settings |
| `client.AccountsAPI.UpdateAccount(ctx)` | Update account |
| `client.AccountsAPI.UpdateBlueskySettings(ctx)` | Update Bluesky account settings |
| `client.AccountsAPI.UpdateChargebeeSettings(ctx)` | Update Chargebee sales settings |
| `client.AccountsAPI.UpdateGohighlevelSettings(ctx)` | Update LeadConnector account settings |
| `client.AccountsAPI.UpdateHubSpotSettings(ctx)` | Update HubSpot account settings |
| `client.AccountsAPI.UpdatePaddleSettings(ctx)` | Update Paddle sales settings |
| `client.AccountsAPI.UpdateSalesforceSettings(ctx)` | Update Salesforce account settings |
| `client.AccountsAPI.UpdateSlackSettings(ctx)` | Update Slack account settings |
| `client.AccountsAPI.UpdateStoreSettings(ctx)` | Update Shopify or WooCommerce store settings |
| `client.AccountsAPI.UpdateStripeSettings(ctx)` | Update Stripe account settings |
| `client.AccountsAPI.UpdateWhopSettings(ctx)` | Update Whop sales settings |
| `client.AccountsAPI.DeleteAccount(ctx)` | Disconnect account |
| `client.GMBReviewsAPI.DeleteGoogleBusinessReviewReply(ctx)` | Delete a review reply |
| `client.GMBReviewsAPI.BatchGetGoogleBusinessReviews(ctx)` | Batch get reviews |
| `client.AccountsAPI.GrantBusinessPartner(ctx)` | Share the Page with a partner business |
| `client.AccountsAPI.MoveAccountToProfile(ctx)` | Move account to another profile |
| `client.GMBReviewsAPI.ReplyToGoogleBusinessReview(ctx)` | Reply to a review |
| `client.AccountsAPI.RevokeBusinessPartner(ctx)` | Revoke a partner business from the Page |
| `client.AccountsAPI.SearchTikTokLocations(ctx)` | Search TikTok location tags |
| `client.AccountsAPI.SendGohighlevelPastWonDeals(ctx)` | Send past LeadConnector won deals as conversions |
| `client.AccountsAPI.StartGohighlevelAudienceSync(ctx)` | Sync a LeadConnector tag to ad audiences |
| `client.AccountsAPI.StopGohighlevelAudienceSync(ctx)` | Stop a LeadConnector tag audience sync |
| `client.AccountsAPI.VerifyGohighlevelFunnelTracking(ctx)` | Check the Zernio tag on a LeadConnector funnel page |

### Profiles
| Method | Description |
|--------|-------------|
| `client.ProfilesAPI.ListProfiles(ctx)` | List profiles |
| `client.ProfilesAPI.CreateProfile(ctx)` | Create profile |
| `client.ProfilesAPI.GetProfile(ctx)` | Get profile |
| `client.ProfilesAPI.GetProfileLimits(ctx)` | Get profile call limits |
| `client.ProfilesAPI.UpdateProfile(ctx)` | Update profile |
| `client.ProfilesAPI.DeleteProfile(ctx)` | Delete profile |

### Analytics
| Method | Description |
|--------|-------------|
| `client.AnalyticsAPI.ListExternalPosts(ctx)` | List an account's synced posts |
| `client.AnalyticsAPI.ListFacebookTaggedPosts(ctx)` | List the posts a Facebook Page is tagged in |
| `client.AnalyticsAPI.ListFacebookVisitorPosts(ctx)` | List visitor posts on a Facebook Page |
| `client.AnalyticsAPI.ListGoogleSearchConsoleSitemaps(ctx)` | List Google Search Console sitemaps |
| `client.AnalyticsAPI.ListPostAuthenticity(ctx)` | List authenticity scores |
| `client.AnalyticsAPI.ListTrackingWindows(ctx)` | List tracking windows |
| `client.AnalyticsAPI.GetAnalytics(ctx)` | Get post analytics |
| `client.AnalyticsAPI.GetAnalyticsDashboard(ctx)` | Get an analytics dashboard |
| `client.AnalyticsAPI.GetAnalyticsDelta(ctx)` | Analytics changed since a cursor |
| `client.AnalyticsAPI.GetAnalyticsShareCard(ctx)` | Get a period's shareable stats |
| `client.AnalyticsAPI.GetAnalyticsShareCardImage(ctx)` | Get a period's share card image |
| `client.AnalyticsAPI.GetBestTimeToPost(ctx)` | Get best times to post |
| `client.AnalyticsAPI.GetCampaignManagerFloodlightReport(ctx)` | Get a Campaign Manager 360 Floodlight report |
| `client.AnalyticsAPI.GetCampaignManagerStandardReport(ctx)` | Get a Campaign Manager 360 standard report |
| `client.AnalyticsAPI.GetContentDecay(ctx)` | Get content performance decay |
| `client.AnalyticsAPI.GetContentFormatBreakdown(ctx)` | Get performance by content format |
| `client.AnalyticsAPI.GetDailyMetrics(ctx)` | Get daily aggregated metrics |
| `client.AnalyticsAPI.GetFacebookDemographics(ctx)` | Get Facebook Page demographics |
| `client.AnalyticsAPI.GetFacebookPageInsights(ctx)` | Get Facebook Page insights |
| `client.AnalyticsAPI.GetFacebookPostEarnings(ctx)` | Get Facebook post monetization earnings |
| `client.AnalyticsAPI.GetFacebookPostReactions(ctx)` | Get Facebook post reactions |
| `client.AnalyticsAPI.GetGoogleAnalyticsMetadata(ctx)` | List Google Analytics (GA4) dimensions and metrics |
| `client.AnalyticsAPI.GetGoogleBusinessPerformance(ctx)` | Get Google Business Profile performance metrics |
| `client.AnalyticsAPI.GetGoogleBusinessSearchKeywords(ctx)` | Get Google Business Profile search keywords |
| `client.AnalyticsAPI.GetInstagramAccountInsights(ctx)` | Get Instagram insights |
| `client.AnalyticsAPI.GetInstagramDemographics(ctx)` | Get Instagram demographics |
| `client.AnalyticsAPI.GetInstagramFollowerHistory(ctx)` | Get Instagram follower history |
| `client.AnalyticsAPI.GetInstagramOnlineFollowers(ctx)` | Get Instagram online followers |
| `client.AnalyticsAPI.GetLinkedInAggregateAnalytics(ctx)` | Get LinkedIn aggregate stats |
| `client.AnalyticsAPI.GetLinkedInDemographics(ctx)` | Get LinkedIn organization follower demographics |
| `client.AnalyticsAPI.GetLinkedInOrgAggregateAnalytics(ctx)` | Get LinkedIn org analytics |
| `client.AnalyticsAPI.GetLinkedInPostAnalytics(ctx)` | Get LinkedIn post stats |
| `client.AnalyticsAPI.GetLinkedInPostReactions(ctx)` | Get LinkedIn post reactions |
| `client.AnalyticsAPI.GetPinterestAccountInsights(ctx)` | Get Pinterest account-level insights |
| `client.AnalyticsAPI.GetPostAuthenticity(ctx)` | Get a post's authenticity score |
| `client.AnalyticsAPI.GetPostSamples(ctx)` | Get post samples |
| `client.AnalyticsAPI.GetPostTimeline(ctx)` | Get post analytics timeline |
| `client.AnalyticsAPI.GetPostingFrequency(ctx)` | Get frequency vs engagement |
| `client.AnalyticsAPI.GetTikTokAccountInsights(ctx)` | Get TikTok account-level insights |
| `client.AnalyticsAPI.GetTikTokDemographics(ctx)` | Get TikTok follower demographics |
| `client.AnalyticsAPI.GetTrackingWindow(ctx)` | Get a tracking window |
| `client.AnalyticsAPI.GetYouTubeChannelInsights(ctx)` | Get YouTube channel insights |
| `client.AnalyticsAPI.GetYouTubeDailyViews(ctx)` | Get YouTube daily views |
| `client.AnalyticsAPI.GetYouTubeDemographics(ctx)` | Get YouTube demographics |
| `client.AnalyticsAPI.GetYouTubeVideoRetention(ctx)` | Get YouTube video retention curve |
| `client.AnalyticsAPI.CancelTrackingWindow(ctx)` | Cancel a tracking window |
| `client.AnalyticsAPI.InspectGoogleSearchConsoleUrl(ctx)` | Inspect a URL in Google Search Console |
| `client.AnalyticsAPI.OpenTrackingWindow(ctx)` | Open a tracking window |
| `client.AnalyticsAPI.QueryGoogleSearchConsoleSearchAnalytics(ctx)` | Query Google Search Console search analytics |
| `client.AnalyticsAPI.RunGoogleAnalyticsRealtimeReport(ctx)` | Run a Google Analytics (GA4) realtime report |
| `client.AnalyticsAPI.RunGoogleAnalyticsReport(ctx)` | Run a Google Analytics (GA4) report |
| `client.AnalyticsAPI.SyncExternalPosts(ctx)` | Sync an external post |

### Account Groups
| Method | Description |
|--------|-------------|
| `client.AccountGroupsAPI.ListAccountGroups(ctx)` | List groups |
| `client.AccountGroupsAPI.CreateAccountGroup(ctx)` | Create group |
| `client.AccountGroupsAPI.UpdateAccountGroup(ctx)` | Update group |
| `client.AccountGroupsAPI.DeleteAccountGroup(ctx)` | Delete group |

### Queue
| Method | Description |
|--------|-------------|
| `client.QueueAPI.ListQueueSlots(ctx)` | List schedules |
| `client.QueueAPI.CreateQueueSlot(ctx)` | Create schedule |
| `client.QueueAPI.GetNextQueueSlot(ctx)` | Get next available slot |
| `client.QueueAPI.UpdateQueueSlot(ctx)` | Update schedule |
| `client.QueueAPI.DeleteQueueSlot(ctx)` | Delete schedule |
| `client.QueueAPI.PreviewQueue(ctx)` | Preview upcoming slots |

### Webhooks
| Method | Description |
|--------|-------------|
| `client.WebhooksAPI.CreateWebhookSettings(ctx)` | Create webhook |
| `client.WebhooksAPI.GetWebhookDeliveryStats(ctx)` | Get delivery stats per webhook |
| `client.WebhooksAPI.GetWebhookLogFacets(ctx)` | Count webhook deliveries by status and event |
| `client.WebhooksAPI.GetWebhookLogHistogram(ctx)` | Count webhook deliveries over time |
| `client.WebhooksAPI.GetWebhookLogs(ctx)` | List webhook delivery logs |
| `client.WebhooksAPI.GetWebhookSettings(ctx)` | List webhooks |
| `client.WebhooksAPI.UpdateWebhookSettings(ctx)` | Update webhook |
| `client.WebhooksAPI.DeleteWebhookSettings(ctx)` | Delete webhook |
| `client.WebhooksAPI.RedeliverWebhookEvent(ctx)` | Redeliver a webhook event |
| `client.WebhooksAPI.TestWebhook(ctx)` | Send test webhook |

### API Keys
| Method | Description |
|--------|-------------|
| `client.APIKeysAPI.ListApiKeys(ctx)` | List keys |
| `client.APIKeysAPI.CreateApiKey(ctx)` | Create key |
| `client.APIKeysAPI.DeleteApiKey(ctx)` | Delete key |
| `client.APIKeysAPI.VerifyCredential(ctx)` | Verify credential |

### Media
| Method | Description |
|--------|-------------|
| `client.MediaAPI.GetMediaPresignedUrl(ctx)` | Get upload URL |
| `client.MediaAPI.PrepareMedia(ctx)` | Prepare media for a platform |

### Users
| Method | Description |
|--------|-------------|
| `client.UsersAPI.ListUsers(ctx)` | List users |
| `client.UsersAPI.GetCurrentUser(ctx)` | Get the current user |
| `client.UsersAPI.GetUser(ctx)` | Get user |
| `client.UsersAPI.RemoveUser(ctx)` | Remove member |

### Usage
| Method | Description |
|--------|-------------|
| `client.UsageAPI.GetAdsAddonAccess(ctx)` | Check ads access |
| `client.UsageAPI.GetAnalyticsAddonAccess(ctx)` | Check Analytics add-on access |
| `client.UsageAPI.GetBilling(ctx)` | Account billing snapshot (plan, cycle, balance, caps, status) |
| `client.UsageAPI.GetBillingDetails(ctx)` | Get billing details |
| `client.UsageAPI.GetCallsUsage(ctx)` | Calling usage and cost |
| `client.UsageAPI.GetInboxAddonAccess(ctx)` | Check Inbox add-on access |
| `client.UsageAPI.GetSmsUsage(ctx)` | SMS usage (volumes) |
| `client.UsageAPI.GetUsage(ctx)` | Usage snapshot (default) or billed-spend metering (with params) |
| `client.UsageAPI.GetUsageStats(ctx)` | Get plan and usage snapshot (plan, limits, payment status) |
| `client.UsageAPI.GetXApiPricing(ctx)` | Get X API pricing table |
| `client.UsageAPI.UpdateAutoUpgrade(ctx)` | Turn plan auto-upgrade on or off |
| `client.UsageAPI.UpdateBillingDetails(ctx)` | Update billing details |

### Logs
| Method | Description |
|--------|-------------|
| `client.LogsAPI.ListLogs(ctx)` | List activity logs |
| `client.LogsAPI.GetLogFacets(ctx)` | Count activity logs by field value |
| `client.LogsAPI.GetLogHistogram(ctx)` | Count activity logs over time |
| `client.LogsAPI.ExportLogs(ctx)` | Export activity logs |

### Connect (OAuth)
| Method | Description |
|--------|-------------|
| `client.ConnectAPI.ListCampaignManagerProfiles(ctx)` | List Campaign Manager 360 profiles for a pending connect |
| `client.ConnectAPI.ListConnectCustomDomains(ctx)` | List the workspace's custom domains |
| `client.ConnectAPI.ListFacebookPages(ctx)` | List Facebook pages |
| `client.ConnectAPI.ListGoogleAnalyticsProperties(ctx)` | List Google Analytics properties for a pending connect |
| `client.ConnectAPI.ListGoogleBusinessCategories(ctx)` | List Google Business Profile categories |
| `client.ConnectAPI.ListGoogleBusinessLocations(ctx)` | List Google Business Profile locations |
| `client.ConnectAPI.ListGoogleSearchConsoleSites(ctx)` | List Search Console sites for a pending connect |
| `client.ConnectAPI.ListInstagramPages(ctx)` | List Pages with a linked Instagram account |
| `client.ConnectAPI.ListLinkedInOrganizations(ctx)` | List LinkedIn orgs |
| `client.ConnectAPI.ListOAuthApps(ctx)` | List your OAuth apps |
| `client.ConnectAPI.ListOrgConnectionUsers(ctx)` | List an organization's users |
| `client.ConnectAPI.ListOrgConnections(ctx)` | List organization connections |
| `client.ConnectAPI.ListPinterestBoardsForSelection(ctx)` | List Pinterest boards |
| `client.ConnectAPI.ListSlackChannels(ctx)` | List Slack channels for the channel picker |
| `client.ConnectAPI.ListSnapchatProfiles(ctx)` | List Snapchat profiles |
| `client.ConnectAPI.ListWhatsAppPhoneNumbers(ctx)` | List numbers for selection |
| `client.ConnectAPI.CreateConnectCustomDomain(ctx)` | Add a custom domain |
| `client.ConnectAPI.CreateGoogleBusinessLocation(ctx)` | Create Google Business Profile location |
| `client.ConnectAPI.CreateGoogleOrgConnection(ctx)` | Start a Google Workspace organization connection |
| `client.ConnectAPI.CreateMicrosoftOrgConnection(ctx)` | Start a Microsoft 365 organization connection |
| `client.ConnectAPI.CreateOAuthApp(ctx)` | Add an OAuth app |
| `client.ConnectAPI.CreatePinterestBoard(ctx)` | Create Pinterest board |
| `client.ConnectAPI.CreatePlatformInvite(ctx)` | Create a connect link |
| `client.ConnectAPI.CreateYoutubePlaylist(ctx)` | Create YouTube playlist |
| `client.ConnectAPI.GetAmazonAdsConnectUrl(ctx)` | Get Amazon Ads OAuth connect URL |
| `client.ConnectAPI.GetCampaignManagerConnectUrl(ctx)` | Get Campaign Manager 360 OAuth connect URL |
| `client.ConnectAPI.GetConnectCustomDomain(ctx)` | Get a custom domain |
| `client.ConnectAPI.GetConnectHandoff(ctx)` | Get a phone handoff |
| `client.ConnectAPI.GetConnectUrl(ctx)` | Get OAuth connect URL |
| `client.ConnectAPI.GetConnectWelcomeScreen(ctx)` | Get the saved welcome screen |
| `client.ConnectAPI.GetEmailConnectUrl(ctx)` | Get a hosted link to connect any mailbox |
| `client.ConnectAPI.GetFacebookPages(ctx)` | List Facebook pages |
| `client.ConnectAPI.GetGmbLocations(ctx)` | List Google Business Profile locations |
| `client.ConnectAPI.GetGohighlevelConnectUrl(ctx)` | Get LeadConnector OAuth connect URL |
| `client.ConnectAPI.GetGoogleAnalyticsConnectUrl(ctx)` | Get Google Analytics OAuth connect URL |
| `client.ConnectAPI.GetGoogleSearchConsoleConnectUrl(ctx)` | Get Google Search Console OAuth connect URL |
| `client.ConnectAPI.GetHubSpotConnectUrl(ctx)` | Get HubSpot OAuth connect URL |
| `client.ConnectAPI.GetLinkedInOrganizations(ctx)` | List LinkedIn orgs |
| `client.ConnectAPI.GetOAuthApp(ctx)` | Get an OAuth app |
| `client.ConnectAPI.GetOrgConnection(ctx)` | Get an organization connection |
| `client.ConnectAPI.GetPageWebhookSubscription(ctx)` | Read an account's webhook subscription |
| `client.ConnectAPI.GetPendingOAuthData(ctx)` | Get pending OAuth data |
| `client.ConnectAPI.GetPinterestBoards(ctx)` | List Pinterest boards |
| `client.ConnectAPI.GetRedditFlairs(ctx)` | List subreddit flairs |
| `client.ConnectAPI.GetRedditSubreddits(ctx)` | List Reddit subreddits |
| `client.ConnectAPI.GetSalesforceConnectUrl(ctx)` | Get Salesforce OAuth connect URL |
| `client.ConnectAPI.GetShopifyConnectUrl(ctx)` | Get Shopify OAuth connect URL |
| `client.ConnectAPI.GetStripeConnectUrl(ctx)` | Get Stripe connect URL |
| `client.ConnectAPI.GetSubredditRules(ctx)` | Get subreddit rules |
| `client.ConnectAPI.GetTelegramConnectStatus(ctx)` | Generate Telegram code |
| `client.ConnectAPI.GetWebflowConnectUrl(ctx)` | Get Webflow OAuth URL |
| `client.ConnectAPI.GetWechatConnectUrl(ctx)` | Get WeChat QR authorization URL |
| `client.ConnectAPI.GetWechatIpWhitelist(ctx)` | Get WeChat IP whitelist |
| `client.ConnectAPI.GetWhatsAppSdkConfig(ctx)` | Get Embedded Signup SDK config |
| `client.ConnectAPI.GetWixConnectUrl(ctx)` | Get Wix site install URL |
| `client.ConnectAPI.GetWordPressAuthUrl(ctx)` | Get WordPress.com OAuth connect URL |
| `client.ConnectAPI.GetYoutubeCaptions(ctx)` | Get a YouTube video transcript |
| `client.ConnectAPI.GetYoutubePlaylists(ctx)` | List YouTube playlists |
| `client.ConnectAPI.UpdateConnectCustomDomain(ctx)` | Turn a custom domain on or off for connect |
| `client.ConnectAPI.UpdateConnectWelcomeScreen(ctx)` | Save the welcome screen |
| `client.ConnectAPI.UpdateFacebookPage(ctx)` | Update Facebook page |
| `client.ConnectAPI.UpdateGmbLocation(ctx)` | Update Google Business Profile location |
| `client.ConnectAPI.UpdateLinkedInOrganization(ctx)` | Switch LinkedIn account type |
| `client.ConnectAPI.UpdateOAuthApp(ctx)` | Update an OAuth app |
| `client.ConnectAPI.UpdateOrgConnection(ctx)` | Update an organization connection |
| `client.ConnectAPI.UpdatePinterestBoards(ctx)` | Set default Pinterest board |
| `client.ConnectAPI.UpdateRedditSubreddits(ctx)` | Set default subreddit |
| `client.ConnectAPI.UpdateYoutubeDefaultPlaylist(ctx)` | Set default YouTube playlist |
| `client.ConnectAPI.DeleteConnectCustomDomain(ctx)` | Remove a custom domain |
| `client.ConnectAPI.DeleteOAuthApp(ctx)` | Remove an OAuth app |
| `client.ConnectAPI.DeleteOrgConnection(ctx)` | Delete an organization connection |
| `client.ConnectAPI.AddOrgConnectionMailbox(ctx)` | Add a mailbox from an organization connection |
| `client.ConnectAPI.AssignGoogleBusinessLocation(ctx)` | Assign Google Business Profile location to another profile |
| `client.ConnectAPI.CompleteMetaAdsBusinessLogin(ctx)` | Complete Meta business login |
| `client.ConnectAPI.CompleteTelegramConnect(ctx)` | Check Telegram status |
| `client.ConnectAPI.CompleteWhatsAppPhoneSelection(ctx)` | Complete number selection |
| `client.ConnectAPI.ConfigureTikTokAdsBrandIdentity(ctx)` | Set TikTok brand identity |
| `client.ConnectAPI.ConnectAdRollAdsCredentials(ctx)` | Connect AdRoll conversions |
| `client.ConnectAPI.ConnectAds(ctx)` | Connect ads for a platform |
| `client.ConnectAPI.ConnectAppLovinAdsCredentials(ctx)` | Connect an AppLovin account (not available yet) |
| `client.ConnectAPI.ConnectAttentiveCredentials(ctx)` | Connect an Attentive company |
| `client.ConnectAPI.ConnectAwinCredentials(ctx)` | Connect an Awin advertiser |
| `client.ConnectAPI.ConnectBlueskyCredentials(ctx)` | Connect Bluesky account |
| `client.ConnectAPI.ConnectChargebeeCredentials(ctx)` | Connect a Chargebee site |
| `client.ConnectAPI.ConnectCriteoAdsCredentials(ctx)` | Connect a Criteo partner |
| `client.ConnectAPI.ConnectCustomEndpointCredentials(ctx)` | Connect a custom endpoint |
| `client.ConnectAPI.ConnectDiscordChannel(ctx)` | Connect a Discord channel |
| `client.ConnectAPI.ConnectImpactCredentials(ctx)` | Connect an Impact program |
| `client.ConnectAPI.ConnectKlaviyoCredentials(ctx)` | Connect a Klaviyo account |
| `client.ConnectAPI.ConnectLineCredentials(ctx)` | Connect LINE Official Account |
| `client.ConnectAPI.ConnectMailchimpCredentials(ctx)` | Connect a Mailchimp account |
| `client.ConnectAPI.ConnectNextdoorAdsCredentials(ctx)` | Connect Nextdoor Ads conversions |
| `client.ConnectAPI.ConnectOpenAIAdsCredentials(ctx)` | Connect an OpenAI Ads account |
| `client.ConnectAPI.ConnectOutbrainAdsCredentials(ctx)` | Connect an Outbrain marketer |
| `client.ConnectAPI.ConnectPaddleCredentials(ctx)` | Connect a Paddle account |
| `client.ConnectAPI.ConnectQuoraAdsCredentials(ctx)` | Connect Quora Ads conversions |
| `client.ConnectAPI.ConnectShopifyWithToken(ctx)` | Connect a Shopify store with a custom-app Admin token |
| `client.ConnectAPI.ConnectSlackChannel(ctx)` | Connect a Slack channel |
| `client.ConnectAPI.ConnectSnapchatAdsCredentials(ctx)` | Connect a Snapchat Ads pixel |
| `client.ConnectAPI.ConnectSpotifyAdsCredentials(ctx)` | Connect Spotify Ads conversions |
| `client.ConnectAPI.ConnectTaboolaAdsCredentials(ctx)` | Connect a Taboola account |
| `client.ConnectAPI.ConnectTradeDeskAdsCredentials(ctx)` | Connect a Trade Desk tracking tag |
| `client.ConnectAPI.ConnectTradeDeskAdsPartner(ctx)` | Connect a Trade Desk partner for ads management |
| `client.ConnectAPI.ConnectWebflowWithSiteToken(ctx)` | Connect Webflow with a site API token |
| `client.ConnectAPI.ConnectWechatCredentials(ctx)` | Connect WeChat Official Account |
| `client.ConnectAPI.ConnectWhatsAppCredentials(ctx)` | Connect WhatsApp via credentials |
| `client.ConnectAPI.ConnectWhatsAppEmbeddedSignup(ctx)` | Connect WhatsApp from Embedded Signup |
| `client.ConnectAPI.ConnectWhopAdsCredentials(ctx)` | Connect a Whop account |
| `client.ConnectAPI.ConnectWordPressWithApplicationPassword(ctx)` | Connect self-hosted WordPress with an application password |
| `client.ConnectAPI.HandleOAuthCallback(ctx)` | Complete OAuth callback |
| `client.ConnectAPI.InitiateTelegramConnect(ctx)` | Connect Telegram directly |
| `client.ConnectAPI.ResyncPageWebhookSubscription(ctx)` | Re-subscribe an account to Zernio's webhooks |
| `client.ConnectAPI.SearchGoogleBusinessLocations(ctx)` | Search existing Google listings |
| `client.ConnectAPI.SelectCampaignManagerProfile(ctx)` | Connect the chosen Campaign Manager 360 profile |
| `client.ConnectAPI.SelectFacebookPage(ctx)` | Select Facebook page |
| `client.ConnectAPI.SelectGoogleAnalyticsProperty(ctx)` | Connect the chosen Google Analytics property |
| `client.ConnectAPI.SelectGoogleBusinessLocation(ctx)` | Select Google Business Profile location |
| `client.ConnectAPI.SelectGoogleSearchConsoleSite(ctx)` | Connect the chosen Search Console site |
| `client.ConnectAPI.SelectInstagramAccount(ctx)` | Select the Page whose Instagram account to connect |
| `client.ConnectAPI.SelectLinkedInOrganization(ctx)` | Select LinkedIn org |
| `client.ConnectAPI.SelectPinterestBoard(ctx)` | Select Pinterest board |
| `client.ConnectAPI.SelectSnapchatProfile(ctx)` | Select Snapchat profile |
| `client.ConnectAPI.SetRedditPostFlair(ctx)` | Set Reddit post flair |
| `client.ConnectAPI.StartMicrosoftAdminConsent(ctx)` | Admin-consent link for a Microsoft tenant |
| `client.ConnectAPI.TestOAuthApp(ctx)` | Check an OAuth app's keys |
| `client.ConnectAPI.VerifyConnectCustomDomain(ctx)` | Check a custom domain's DNS records now |
| `client.ConnectAPI.VerifyOrgConnection(ctx)` | Verify an organization connection |
| `client.ConnectAPI.VoteRedditThing(ctx)` | Vote on a Reddit post or comment |

### Reddit
| Method | Description |
|--------|-------------|
| `client.RedditSearchAPI.GetRedditFeed(ctx)` | Get subreddit feed |
| `client.RedditSearchAPI.GetRedditPostComments(ctx)` | Get the comments of a Reddit post |
| `client.RedditSearchAPI.SearchReddit(ctx)` | Search posts |

### Account Settings
| Method | Description |
|--------|-------------|
| `client.AccountSettingsAPI.ListFacebookAlbums(ctx)` | List a Facebook Page's photo albums |
| `client.AccountSettingsAPI.ListFacebookBlockedUsers(ctx)` | List the people blocked on a Facebook Page |
| `client.AccountSettingsAPI.GetFacebookPageImages(ctx)` | Get a Facebook Page's profile picture and cover |
| `client.AccountSettingsAPI.GetFacebookPageInfo(ctx)` | Get a Facebook Page's public info |
| `client.AccountSettingsAPI.GetInstagramIceBreakers(ctx)` | Get IG ice breakers |
| `client.AccountSettingsAPI.GetMessengerGetStarted(ctx)` | Get FB Get Started button |
| `client.AccountSettingsAPI.GetMessengerGreeting(ctx)` | Get FB greeting text |
| `client.AccountSettingsAPI.GetMessengerIceBreakers(ctx)` | Get FB ice breakers |
| `client.AccountSettingsAPI.GetMessengerMenu(ctx)` | Get persistent menu |
| `client.AccountSettingsAPI.GetTelegramCommands(ctx)` | Get TG bot commands |
| `client.AccountSettingsAPI.GetWechatServerConfig(ctx)` | Get WeChat server config |
| `client.AccountSettingsAPI.UpdateFacebookPageImages(ctx)` | Set a Facebook Page's profile picture or cover |
| `client.AccountSettingsAPI.UpdateFacebookPageInfo(ctx)` | Update a Facebook Page's public info |
| `client.AccountSettingsAPI.DeleteInstagramIceBreakers(ctx)` | Delete IG ice breakers |
| `client.AccountSettingsAPI.DeleteMessengerGetStarted(ctx)` | Delete FB Get Started button |
| `client.AccountSettingsAPI.DeleteMessengerGreeting(ctx)` | Delete FB greeting text |
| `client.AccountSettingsAPI.DeleteMessengerIceBreakers(ctx)` | Delete FB ice breakers |
| `client.AccountSettingsAPI.DeleteMessengerMenu(ctx)` | Delete persistent menu |
| `client.AccountSettingsAPI.DeleteTelegramCommands(ctx)` | Delete TG bot commands |
| `client.AccountSettingsAPI.BlockFacebookUser(ctx)` | Block a person on a Facebook Page |
| `client.AccountSettingsAPI.SetInstagramIceBreakers(ctx)` | Set IG ice breakers |
| `client.AccountSettingsAPI.SetMessengerGetStarted(ctx)` | Set FB Get Started button |
| `client.AccountSettingsAPI.SetMessengerGreeting(ctx)` | Set FB greeting text |
| `client.AccountSettingsAPI.SetMessengerIceBreakers(ctx)` | Set FB ice breakers |
| `client.AccountSettingsAPI.SetMessengerMenu(ctx)` | Set persistent menu |
| `client.AccountSettingsAPI.SetTelegramCommands(ctx)` | Set TG bot commands |
| `client.AccountSettingsAPI.UnblockFacebookUser(ctx)` | Unblock a person on a Facebook Page |

### Ad Accounts
| Method | Description |
|--------|-------------|
| `client.AdAccountsAPI.ListAccountCallAssets(ctx)` | List account call assets |
| `client.AdAccountsAPI.ListAccountCallouts(ctx)` | List account callouts |
| `client.AdAccountsAPI.ListAccountSitelinks(ctx)` | List account sitelinks |
| `client.AdAccountsAPI.ListAccountStructuredSnippets(ctx)` | List account snippets |
| `client.AdAccountsAPI.ListAdAccountUserInvitationApprovals(ctx)` | List invitations awaiting multi-party approval |
| `client.AdAccountsAPI.ListAdAccountUserInvitations(ctx)` | List user access invitations |
| `client.AdAccountsAPI.ListAdAccountUsers(ctx)` | Ad account users |
| `client.AdAccountsAPI.ListAdAccounts(ctx)` | List ad accounts |
| `client.AdAccountsAPI.ListAdLabels(ctx)` | List ad labels |
| `client.AdAccountsAPI.ListAdNegativeKeywordLists(ctx)` | List negative keyword lists |
| `client.AdAccountsAPI.ListAdStudies(ctx)` | A/B tests and lift studies |
| `client.AdAccountsAPI.ListAdsBusinessCenters(ctx)` | List TikTok Business Centers |
| `client.AdAccountsAPI.ListAdsInstagramAccounts(ctx)` | List Instagram ad identities |
| `client.AdAccountsAPI.ListAdsInstagramPosts(ctx)` | List Instagram posts to boost |
| `client.AdAccountsAPI.ListAdvertisableApplications(ctx)` | List advertisable apps |
| `client.AdAccountsAPI.ListCustomConversions(ctx)` | List custom conversions |
| `client.AdAccountsAPI.ListHighDemandPeriods(ctx)` | List high-demand periods |
| `client.AdAccountsAPI.ListManagedAdReviews(ctx)` | List the Zernio check of ads |
| `client.AdAccountsAPI.ListMetaBusinessUsers(ctx)` | Business users |
| `client.AdAccountsAPI.ListMetaBusinesses(ctx)` | Businesses list |
| `client.AdAccountsAPI.ListPageUsers(ctx)` | Page users of a business |
| `client.AdAccountsAPI.ListTikTokAdPixels(ctx)` | List TikTok ad pixels |
| `client.AdAccountsAPI.ListValueRuleSets(ctx)` | List value rule sets |
| `client.AdAccountsAPI.CreateAdAccount(ctx)` | Create ad account |
| `client.AdAccountsAPI.CreateAdLabel(ctx)` | Create a Google Ads label |
| `client.AdAccountsAPI.CreateAdNegativeKeywordList(ctx)` | Create a negative keyword list |
| `client.AdAccountsAPI.CreateCustomConversion(ctx)` | Create custom conversion |
| `client.AdAccountsAPI.CreateHighDemandPeriod(ctx)` | Schedule a budget increase |
| `client.AdAccountsAPI.CreateManagedAdAccountPagePortfolio(ctx)` | Create a business portfolio for the Page |
| `client.AdAccountsAPI.CreateManagedAdsDocumentUpload(ctx)` | Get an upload link for a verification document |
| `client.AdAccountsAPI.CreateManagedAdsEnrollment(ctx)` | Apply for ad accounts by Zernio |
| `client.AdAccountsAPI.CreateValueRuleSet(ctx)` | Create a value rule set |
| `client.AdAccountsAPI.CreateZernioManagedAdAccount(ctx)` | Open an ad account by Zernio |
| `client.AdAccountsAPI.GetAdAccountBilling(ctx)` | Get ad account billing |
| `client.AdAccountsAPI.GetAdAccountFinance(ctx)` | Ad account finances |
| `client.AdAccountsAPI.GetAdAccountHealth(ctx)` | Check an ad account before creating ads |
| `client.AdAccountsAPI.GetAdAccountHierarchy(ctx)` | Get manager account hierarchy |
| `client.AdAccountsAPI.GetAdAccountLiveEntities(ctx)` | Read an ad account's campaigns and ad sets live |
| `client.AdAccountsAPI.GetAdBudget(ctx)` | Get the ad budget of ad accounts by Zernio |
| `client.AdAccountsAPI.GetAdComments(ctx)` | List comments on an ad |
| `client.AdAccountsAPI.GetAdNegativeKeywordList(ctx)` | Get a negative keyword list |
| `client.AdAccountsAPI.GetAdSpendStatement(ctx)` | Get the ad spend statement |
| `client.AdAccountsAPI.GetAdsActivityLog(ctx)` | Ad account change / audit log |
| `client.AdAccountsAPI.GetDsaDefaults(ctx)` | Get ad account DSA defaults |
| `client.AdAccountsAPI.GetDsaRecommendations(ctx)` | Get DSA recommendations |
| `client.AdAccountsAPI.GetIosFourteenCampaignLimits(ctx)` | Get iOS 14 campaign limits |
| `client.AdAccountsAPI.GetManagedAdAccountPage(ctx)` | Get the Page step of a Meta ad account by Zernio |
| `client.AdAccountsAPI.GetManagedAdsCapabilities(ctx)` | What ad accounts by Zernio cannot run |
| `client.AdAccountsAPI.GetManagedAdsEnrollment(ctx)` | Get the application for ad accounts by Zernio |
| `client.AdAccountsAPI.GetManagedAppAuthorization(ctx)` | Check a Meta app's authorization of an ad account by Zernio |
| `client.AdAccountsAPI.GetManagedMerchantCenter(ctx)` | Get the Merchant Center of a Google ad account by Zernio |
| `client.AdAccountsAPI.GetValueRuleSet(ctx)` | Read a value rule set |
| `client.AdAccountsAPI.UpdateAccountCallAssets(ctx)` | Update account call assets |
| `client.AdAccountsAPI.UpdateAccountCallouts(ctx)` | Update account callouts |
| `client.AdAccountsAPI.UpdateAccountSitelinks(ctx)` | Update account sitelinks |
| `client.AdAccountsAPI.UpdateAccountStructuredSnippets(ctx)` | Update account snippets |
| `client.AdAccountsAPI.UpdateAdAccount(ctx)` | Update ad account settings |
| `client.AdAccountsAPI.UpdateAdAccountManagerLink(ctx)` | Accept, decline, cancel or end a manager link |
| `client.AdAccountsAPI.UpdateAdLabel(ctx)` | Update a Google Ads label |
| `client.AdAccountsAPI.UpdateAdNegativeKeywordList(ctx)` | Rename a negative keyword list |
| `client.AdAccountsAPI.UpdateManagedAdsEnrollment(ctx)` | Add verification details to the application |
| `client.AdAccountsAPI.UpdateValueRuleSet(ctx)` | Replace a value rule set |
| `client.AdAccountsAPI.DeleteAdComment(ctx)` | Delete an ad comment |
| `client.AdAccountsAPI.DeleteAdNegativeKeywordList(ctx)` | Delete a negative keyword list |
| `client.AdAccountsAPI.DeleteValueRuleSet(ctx)` | Delete a value rule set |
| `client.AdAccountsAPI.AddAccountCallAssets(ctx)` | Add account call assets |
| `client.AdAccountsAPI.AddAccountCallouts(ctx)` | Add account callouts |
| `client.AdAccountsAPI.AddAccountSitelinks(ctx)` | Add account sitelinks |
| `client.AdAccountsAPI.AddAccountStructuredSnippets(ctx)` | Add account snippets |
| `client.AdAccountsAPI.AnswerManagedAdsInfoRequest(ctx)` | Answer the review's request for a detail |
| `client.AdAccountsAPI.AskManagedAdsOwner(ctx)` | Ask an owner to finish the application |
| `client.AdAccountsAPI.AssignAdAccountUser(ctx)` | Assign a user to an ad account |
| `client.AdAccountsAPI.AssignPageUser(ctx)` | Assign a user to a Page |
| `client.AdAccountsAPI.AttachAdLabel(ctx)` | Attach a Google Ads label |
| `client.AdAccountsAPI.ChangeManagedAdsContactEmail(ctx)` | Deprecated; update a pending application's contact email without sending a code |
| `client.AdAccountsAPI.CheckManagedAdAccountPage(ctx)` | Re-check the Page step now |
| `client.AdAccountsAPI.CheckManagedMerchantCenter(ctx)` | Check the Merchant Center website now |
| `client.AdAccountsAPI.CloseManagedAdAccount(ctx)` | Close an ad account by Zernio |
| `client.AdAccountsAPI.ConnectManagedAdAccountConversions(ctx)` | Connect conversion tracking to an ad account by Zernio |
| `client.AdAccountsAPI.ConnectManagedAdAccountPage(ctx)` | Connect a Page to a Meta ad account by Zernio |
| `client.AdAccountsAPI.DetachAdLabel(ctx)` | Detach a Google Ads label |
| `client.AdAccountsAPI.DisputeManagedAdReview(ctx)` | Ask a person to review an ad |
| `client.AdAccountsAPI.EditAdNegativeKeywordListKeywords(ctx)` | Add or remove negative list keywords |
| `client.AdAccountsAPI.HideAdComment(ctx)` | Hide or unhide an ad comment |
| `client.AdAccountsAPI.InviteAdAccountToManager(ctx)` | Invite a client account to a manager |
| `client.AdAccountsAPI.InviteAdAccountUser(ctx)` | Invite a user to an ad account by email |
| `client.AdAccountsAPI.KeepManagedAdAccount(ctx)` | Keep an unused ad account by Zernio |
| `client.AdAccountsAPI.PauseManagedAdAccount(ctx)` | Pause an ad account by Zernio |
| `client.AdAccountsAPI.PrefillManagedAdsEnrollment(ctx)` | Look up the business in a public registry |
| `client.AdAccountsAPI.RecheckManagedAdReview(ctx)` | Ask for a recheck of a paused ad |
| `client.AdAccountsAPI.RemoveAccountCallAsset(ctx)` | Remove account call asset |
| `client.AdAccountsAPI.RemoveAccountCallout(ctx)` | Remove account callout |
| `client.AdAccountsAPI.RemoveAccountSitelink(ctx)` | Remove account sitelink |
| `client.AdAccountsAPI.RemoveAccountStructuredSnippet(ctx)` | Remove account snippet |
| `client.AdAccountsAPI.RemoveAdAccountUser(ctx)` | Remove a user from an ad account |
| `client.AdAccountsAPI.RemoveAdLabel(ctx)` | Remove a Google Ads label |
| `client.AdAccountsAPI.RemovePageUser(ctx)` | Remove a user from a Page |
| `client.AdAccountsAPI.ReplaceAdNegativeKeywordListKeywords(ctx)` | Replace negative list keywords |
| `client.AdAccountsAPI.ReplyToAdComment(ctx)` | Reply to an ad comment |
| `client.AdAccountsAPI.ResendManagedAdsVerification(ctx)` | Deprecated no-op; email verification codes are no longer sent |
| `client.AdAccountsAPI.ResumeManagedAdAccount(ctx)` | Resume an ad account by Zernio |
| `client.AdAccountsAPI.RevokeAdAccountUserInvitation(ctx)` | Revoke a user access invitation |
| `client.AdAccountsAPI.SetManagedAdAccountMonthlyCap(ctx)` | Set the monthly cap of an ad account by Zernio |
| `client.AdAccountsAPI.SetUpAdAccountBilling(ctx)` | Set up ad account billing (monthly invoicing) |
| `client.AdAccountsAPI.StartManagedMerchantCenter(ctx)` | Set up Merchant Center for a Google ad account by Zernio |
| `client.AdAccountsAPI.StopManagedAdAccountSpend(ctx)` | Stop all ad spend on an ad account by Zernio |
| `client.AdAccountsAPI.VerifyManagedAdsContactEmail(ctx)` | Deprecated no-op; email verification codes are no longer required |
| `client.AdAccountsAPI.WithdrawAdAccountUserInvitationApproval(ctx)` | Withdraw an invitation awaiting multi-party approval |

### Ad Audiences
| Method | Description |
|--------|-------------|
| `client.AdAudiencesAPI.ListAdAudiences(ctx)` | List custom audiences |
| `client.AdAudiencesAPI.ListMetaSavedAudiences(ctx)` | List Meta saved audiences |
| `client.AdAudiencesAPI.CreateAdAudience(ctx)` | Create custom audience |
| `client.AdAudiencesAPI.GetAdAudience(ctx)` | Get audience details |
| `client.AdAudiencesAPI.GetMetaSavedAudience(ctx)` | Read a Meta saved audience |
| `client.AdAudiencesAPI.UpdateAdAudience(ctx)` | Update an audience |
| `client.AdAudiencesAPI.DeleteAdAudience(ctx)` | Delete custom audience |
| `client.AdAudiencesAPI.AddUsersToAdAudience(ctx)` | Add users to audience |
| `client.AdAudiencesAPI.RemoveUsersFromAdAudience(ctx)` | Remove users from audience |
| `client.AdAudiencesAPI.ReplaceAdAudienceCompanies(ctx)` | Replace audience companies |

### Ad Campaign Results
| Method | Description |
|--------|-------------|
| `client.AdCampaignResultsAPI.ListCampaignResultConversionActions(ctx)` | List Google conversion actions for formulas |
| `client.AdCampaignResultsAPI.ListCampaignResultMetrics(ctx)` | List your result metrics |
| `client.AdCampaignResultsAPI.ListCampaignResults(ctx)` | List your results per campaign |
| `client.AdCampaignResultsAPI.GetCampaignResultEvents(ctx)` | List the events that count as campaign results |
| `client.AdCampaignResultsAPI.GetCampaignResultProfit(ctx)` | Get your profit setting |
| `client.AdCampaignResultsAPI.GetCampaignResultsTotals(ctx)` | Get your results totals |
| `client.AdCampaignResultsAPI.GetCampaignResultsUpload(ctx)` | Check a results upload |
| `client.AdCampaignResultsAPI.GetTagNewAds(ctx)` | Get the Tag new ads setting |
| `client.AdCampaignResultsAPI.DeleteCampaignResultMetric(ctx)` | Delete a formula |
| `client.AdCampaignResultsAPI.SetCampaignResultEvents(ctx)` | Choose the events that count as campaign results |
| `client.AdCampaignResultsAPI.SetCampaignResultMetric(ctx)` | Name a result metric or define a formula |
| `client.AdCampaignResultsAPI.SetCampaignResultProfit(ctx)` | Set your margin and cost per order |
| `client.AdCampaignResultsAPI.SetTagNewAds(ctx)` | Turn Tag new ads on or off |
| `client.AdCampaignResultsAPI.UploadCampaignResults(ctx)` | Upload your results per campaign |

### Ad Campaigns
| Method | Description |
|--------|-------------|
| `client.AdCampaignsAPI.ListAdCampaigns(ctx)` | List campaigns |
| `client.AdCampaignsAPI.ListAdGroupAssets(ctx)` | List ad-group assets |
| `client.AdCampaignsAPI.ListAdKeywords(ctx)` | List Search keywords |
| `client.AdCampaignsAPI.ListAdSets(ctx)` | List ad sets |
| `client.AdCampaignsAPI.ListAds(ctx)` | List ads |
| `client.AdCampaignsAPI.ListAdsAlerts(ctx)` | List ads that need attention |
| `client.AdCampaignsAPI.ListAdsByPerformance(ctx)` | Rank ads by performance |
| `client.AdCampaignsAPI.ListBidStrategies(ctx)` | List portfolio bid strategies |
| `client.AdCampaignsAPI.ListCampaignAssets(ctx)` | List campaign assets |
| `client.AdCampaignsAPI.ListCampaignNegativeKeywordLists(ctx)` | List campaign negative lists |
| `client.AdCampaignsAPI.ListCampaignNegativeKeywords(ctx)` | List campaign-level negative keywords |
| `client.AdCampaignsAPI.ListGoogleAssetGroups(ctx)` | List Performance Max asset groups |
| `client.AdCampaignsAPI.ListGoogleRecommendations(ctx)` | List Google Ads recommendations |
| `client.AdCampaignsAPI.ListSharedBudgets(ctx)` | List shared budgets |
| `client.AdCampaignsAPI.ListTikTokSmartPlusReviews(ctx)` | Review status of every TikTok Smart+ ad of an advertiser |
| `client.AdCampaignsAPI.BulkUpdateAdCampaignStatus(ctx)` | Pause or resume many campaigns |
| `client.AdCampaignsAPI.CreateAdCampaign(ctx)` | Create a standalone campaign |
| `client.AdCampaignsAPI.CreateAdSet(ctx)` | Create a standalone ad group |
| `client.AdCampaignsAPI.CreateBidStrategy(ctx)` | Create portfolio bid strategy |
| `client.AdCampaignsAPI.CreateGoogleAssetGroup(ctx)` | Create a Performance Max asset group |
| `client.AdCampaignsAPI.CreateSharedBudget(ctx)` | Create a shared budget |
| `client.AdCampaignsAPI.CreateStandaloneAd(ctx)` | Create standalone ad |
| `client.AdCampaignsAPI.GetAd(ctx)` | Get ad details |
| `client.AdCampaignsAPI.GetAdCampaignDetails(ctx)` | Get live campaign details |
| `client.AdCampaignsAPI.GetAdReview(ctx)` | Read the platform's review verdict for an ad |
| `client.AdCampaignsAPI.GetAdSetDetails(ctx)` | Get live ad-set details |
| `client.AdCampaignsAPI.GetAdSetTargeting(ctx)` | Read an ad group's targeting and schedule |
| `client.AdCampaignsAPI.GetAdTree(ctx)` | Get campaign tree |
| `client.AdCampaignsAPI.GetAdsTimeline(ctx)` | Get daily account metrics |
| `client.AdCampaignsAPI.GetCampaignAdSchedule(ctx)` | Read a campaign's ad schedule (dayparting) |
| `client.AdCampaignsAPI.GetCampaignBidding(ctx)` | Read a campaign's current bidding |
| `client.AdCampaignsAPI.GetCampaignConversionGoals(ctx)` | Get campaign conversion goals |
| `client.AdCampaignsAPI.GetCampaignTargeting(ctx)` | Read a Google campaign's device, location, excluded location, language, and user list targeting |
| `client.AdCampaignsAPI.GetGoogleAssetGroup(ctx)` | Get a Performance Max asset group |
| `client.AdCampaignsAPI.GetTikTokSmartPlusAdReview(ctx)` | Review status of each creative in a TikTok Smart+ ad |
| `client.AdCampaignsAPI.UpdateAd(ctx)` | Update ad |
| `client.AdCampaignsAPI.UpdateAdCampaign(ctx)` | Update a campaign |
| `client.AdCampaignsAPI.UpdateAdCampaignStatus(ctx)` | Pause or resume a campaign |
| `client.AdCampaignsAPI.UpdateAdGroupAssets(ctx)` | Update ad-group assets |
| `client.AdCampaignsAPI.UpdateAdKeyword(ctx)` | Update a Search keyword |
| `client.AdCampaignsAPI.UpdateAdSet(ctx)` | Update an ad set |
| `client.AdCampaignsAPI.UpdateAdSetStatus(ctx)` | Pause or resume a single ad set |
| `client.AdCampaignsAPI.UpdateAdStatus(ctx)` | Pause or resume a single ad |
| `client.AdCampaignsAPI.UpdateBidStrategy(ctx)` | Update portfolio bid strategy |
| `client.AdCampaignsAPI.UpdateCampaignAdSchedule(ctx)` | Replace a campaign's ad schedule (dayparting) |
| `client.AdCampaignsAPI.UpdateCampaignAssets(ctx)` | Update campaign assets |
| `client.AdCampaignsAPI.UpdateCampaignConversionGoals(ctx)` | Update campaign conversion goals |
| `client.AdCampaignsAPI.UpdateCampaignTargeting(ctx)` | Edit a Google campaign's device, location, excluded location, language, user list, or audience mode targeting |
| `client.AdCampaignsAPI.UpdateGoogleAssetGroup(ctx)` | Update a Performance Max asset group |
| `client.AdCampaignsAPI.DeleteAd(ctx)` | Cancel an ad |
| `client.AdCampaignsAPI.DeleteAdCampaign(ctx)` | Delete a campaign |
| `client.AdCampaignsAPI.DeleteAdSet(ctx)` | Delete an ad set |
| `client.AdCampaignsAPI.AddAdKeywords(ctx)` | Add Search ad-group keywords |
| `client.AdCampaignsAPI.ApplyGoogleRecommendations(ctx)` | Apply Google Ads recommendations |
| `client.AdCampaignsAPI.AttachAdGroupAssets(ctx)` | Attach ad-group assets |
| `client.AdCampaignsAPI.AttachCampaignAssets(ctx)` | Attach campaign assets |
| `client.AdCampaignsAPI.BoostPost(ctx)` | Boost post as ad |
| `client.AdCampaignsAPI.DismissAdsAlert(ctx)` | Dismiss an ads alert |
| `client.AdCampaignsAPI.DismissGoogleRecommendations(ctx)` | Dismiss Google Ads recommendations |
| `client.AdCampaignsAPI.DuplicateAd(ctx)` | Duplicate an ad |
| `client.AdCampaignsAPI.DuplicateAdCampaign(ctx)` | Duplicate a campaign |
| `client.AdCampaignsAPI.DuplicateAdSet(ctx)` | Duplicate an ad set |
| `client.AdCampaignsAPI.EditCampaignNegativeKeywordLists(ctx)` | Attach or detach campaign negative lists |
| `client.AdCampaignsAPI.EditCampaignNegativeKeywords(ctx)` | Add or remove campaign-level negative keywords |
| `client.AdCampaignsAPI.EditGoogleAssetGroupAssets(ctx)` | Link or unlink asset group assets |
| `client.AdCampaignsAPI.RemoveAdGroupAssets(ctx)` | Remove ad-group assets |
| `client.AdCampaignsAPI.RemoveAdKeyword(ctx)` | Remove a Search keyword |
| `client.AdCampaignsAPI.RemoveCampaignAssets(ctx)` | Remove campaign assets |
| `client.AdCampaignsAPI.RemoveGoogleAssetGroup(ctx)` | Remove a Performance Max asset group |
| `client.AdCampaignsAPI.ReplaceCampaignNegativeKeywordLists(ctx)` | Replace campaign negative lists |
| `client.AdCampaignsAPI.ReplaceCampaignNegativeKeywords(ctx)` | Replace campaign-level negative keywords |
| `client.AdCampaignsAPI.ReplaceGoogleListingGroupFilters(ctx)` | Replace an asset group's listing-group tree |

### Ad Changes
| Method | Description |
|--------|-------------|
| `client.AdChangesAPI.ListAdChanges(ctx)` | List staged ad changes |
| `client.AdChangesAPI.GetAdChange(ctx)` | Get a staged ad change |
| `client.AdChangesAPI.UpdateAdChange(ctx)` | Edit or refresh a staged ad change |
| `client.AdChangesAPI.ConfirmAdChange(ctx)` | Confirm a staged ad change |
| `client.AdChangesAPI.DiscardAdChange(ctx)` | Discard a staged ad change |
| `client.AdChangesAPI.RestageAdChange(ctx)` | Stage a failed ad change again |

### Ad Creatives
| Method | Description |
|--------|-------------|
| `client.AdCreativesAPI.ListAdCreatives(ctx)` | Creative library |
| `client.AdCreativesAPI.ListAdImages(ctx)` | Ad image library |
| `client.AdCreativesAPI.ListAdVideos(ctx)` | Ad video library |
| `client.AdCreativesAPI.ListAdsTikTokIdentities(ctx)` | List TikTok ad identities |
| `client.AdCreativesAPI.ListPartnershipAdContent(ctx)` | List partnership ad content |
| `client.AdCreativesAPI.ListPartnershipAdPermissions(ctx)` | List partnership permissions |
| `client.AdCreativesAPI.ListPartnershipBoostAccess(ctx)` | List brands allowed to boost a post |
| `client.AdCreativesAPI.ListPartnershipCreatorPosts(ctx)` | List creator posts |
| `client.AdCreativesAPI.CreateAdCreative(ctx)` | Create a standalone creative |
| `client.AdCreativesAPI.CreatePartnershipAdCode(ctx)` | Create a partnership ad code |
| `client.AdCreativesAPI.GetAdCreative(ctx)` | Creative details |
| `client.AdCreativesAPI.GetAdMedia(ctx)` | Direct video and image URLs for an ad |
| `client.AdCreativesAPI.GetAdPreviews(ctx)` | Render previews of an existing ad |
| `client.AdCreativesAPI.GetAdVideoStatus(ctx)` | Get ad video processing status |
| `client.AdCreativesAPI.UpdateAdCreative(ctx)` | Rename a creative |
| `client.AdCreativesAPI.DeleteAdCreative(ctx)` | Delete a creative |
| `client.AdCreativesAPI.DeleteAdVideo(ctx)` | Delete an ad video |
| `client.AdCreativesAPI.DeletePartnershipAdCode(ctx)` | Delete a partnership ad code |
| `client.AdCreativesAPI.ApprovePartnershipCreator(ctx)` | Approve a creator |
| `client.AdCreativesAPI.CheckPartnershipApprovedCreators(ctx)` | Check approved creators |
| `client.AdCreativesAPI.GenerateAdPreviews(ctx)` | Render pre-create ad previews |
| `client.AdCreativesAPI.RemovePartnershipApprovedCreator(ctx)` | Remove an approved creator |
| `client.AdCreativesAPI.SetPartnershipAdPermission(ctx)` | Set partnership permission |
| `client.AdCreativesAPI.SetPartnershipBoostAccess(ctx)` | Allow or stop a brand boosting a post |
| `client.AdCreativesAPI.UploadAdImage(ctx)` | Upload an ad image from base64 |
| `client.AdCreativesAPI.UploadAdVideo(ctx)` | Upload an ad video |

### Ad Insights
| Method | Description |
|--------|-------------|
| `client.AdInsightsAPI.ListLocalServicesLeadConversations(ctx)` | List lead conversations |
| `client.AdInsightsAPI.ListLocalServicesLeads(ctx)` | Google Local Services Ads leads |
| `client.AdInsightsAPI.CreateAdInsightsReport(ctx)` | Submit async insights report |
| `client.AdInsightsAPI.GetAdAnalytics(ctx)` | Get ad analytics |
| `client.AdInsightsAPI.GetAdInsightsReport(ctx)` | Poll an async insights report run |
| `client.AdInsightsAPI.GetAdsSearchTerms(ctx)` | Search terms report |
| `client.AdInsightsAPI.GetCampaignAnalytics(ctx)` | Get campaign analytics |
| `client.AdInsightsAPI.GetTikTokSmartPlusMaterialReport(ctx)` | Per-creative performance inside TikTok Smart+ ads |
| `client.AdInsightsAPI.GenerateKeywordHistoricalMetrics(ctx)` | Get historical keyword metrics |
| `client.AdInsightsAPI.GenerateKeywordIdeas(ctx)` | Generate keyword ideas |
| `client.AdInsightsAPI.QueryAdInsights(ctx)` | Flexible live insights query |

### Ad Library
| Method | Description |
|--------|-------------|
| `client.AdLibraryAPI.SearchAdLibrary(ctx)` | Search the public Ad Library |

### Ad Rules
| Method | Description |
|--------|-------------|
| `client.AdRulesAPI.ListAdAccountRuleAlerts(ctx)` | List an ad account's open alerts |
| `client.AdRulesAPI.ListAdRuleActivity(ctx)` | List every change ad rules made |
| `client.AdRulesAPI.ListAdRuleAlerts(ctx)` | List a rule's alerts |
| `client.AdRulesAPI.ListAdRuleRuns(ctx)` | List an ad rule's runs |
| `client.AdRulesAPI.ListAdRuleTemplates(ctx)` | List ready-made ad rules |
| `client.AdRulesAPI.ListAdRules(ctx)` | List ad rules |
| `client.AdRulesAPI.CreateAdRule(ctx)` | Create an ad rule |
| `client.AdRulesAPI.GetAdRule(ctx)` | Get an ad rule |
| `client.AdRulesAPI.GetAdRuleHourlyWindows(ctx)` | Check whether an ad account has hourly windows |
| `client.AdRulesAPI.UpdateAdRule(ctx)` | Update an ad rule |
| `client.AdRulesAPI.DeleteAdRule(ctx)` | Delete an ad rule |
| `client.AdRulesAPI.PreviewAdRule(ctx)` | Preview an ad rule |
| `client.AdRulesAPI.UndoAdRuleActivity(ctx)` | Undo a change an ad rule made |

### Ad Targeting
| Method | Description |
|--------|-------------|
| `client.AdTargetingAPI.GetLinkedInBidPricing(ctx)` | Suggested bid and budget bounds |
| `client.AdTargetingAPI.GetLinkedInSupplyForecast(ctx)` | Forecast ad delivery |
| `client.AdTargetingAPI.BrowseAdTargeting(ctx)` | Browse targeting categories |
| `client.AdTargetingAPI.EstimateAdReach(ctx)` | Estimate audience reach |
| `client.AdTargetingAPI.SearchAdInterests(ctx)` | Search targeting interests |
| `client.AdTargetingAPI.SearchAdTargeting(ctx)` | Search targeting options |

### Automations
| Method | Description |
|--------|-------------|
| `client.AutomationsAPI.ListAiProviderKeys(ctx)` | List AI provider keys |
| `client.AutomationsAPI.ListAutomationActions(ctx)` | List automation actions |
| `client.AutomationsAPI.ListAutomationApprovals(ctx)` | List an automation's approval requests |
| `client.AutomationsAPI.ListAutomationChecks(ctx)` | List an automation's checks |
| `client.AutomationsAPI.ListAutomationRuns(ctx)` | List an automation's runs |
| `client.AutomationsAPI.ListAutomationTemplates(ctx)` | List automation templates |
| `client.AutomationsAPI.ListAutomations(ctx)` | List automations |
| `client.AutomationsAPI.CreateAutomation(ctx)` | Create an automation |
| `client.AutomationsAPI.CreateAutomationTemplate(ctx)` | Create an automation template |
| `client.AutomationsAPI.GetAutomation(ctx)` | Get an automation |
| `client.AutomationsAPI.GetAutomationApproval(ctx)` | Get an approval request |
| `client.AutomationsAPI.GetAutomationCatalog(ctx)` | Get the automations catalog |
| `client.AutomationsAPI.GetAutomationControls(ctx)` | Get automation controls |
| `client.AutomationsAPI.GetAutomationRun(ctx)` | Get one run of an automation |
| `client.AutomationsAPI.GetAutomationTemplate(ctx)` | Get an automation template |
| `client.AutomationsAPI.GetAutomationTestSample(ctx)` | Get a sample test body for an automation |
| `client.AutomationsAPI.GetSharedAutomationTemplate(ctx)` | Get a shared automation template |
| `client.AutomationsAPI.GetZernioAutomationTemplate(ctx)` | Get a Zernio automation template |
| `client.AutomationsAPI.UpdateAiProviderFallback(ctx)` | Let members use the workspace's AI keys |
| `client.AutomationsAPI.UpdateAutomation(ctx)` | Edit an automation |
| `client.AutomationsAPI.UpdateAutomationAdAccountControls(ctx)` | Update one ad account's controls |
| `client.AutomationsAPI.UpdateAutomationControls(ctx)` | Turn every ad automation off or on |
| `client.AutomationsAPI.UpdateAutomationTemplate(ctx)` | Update an automation template |
| `client.AutomationsAPI.DeleteAiProviderKey(ctx)` | Remove an AI provider key |
| `client.AutomationsAPI.DeleteAutomation(ctx)` | Delete an automation |
| `client.AutomationsAPI.DeleteAutomationTemplate(ctx)` | Delete an automation template |
| `client.AutomationsAPI.ActivateAutomation(ctx)` | Turn an automation on |
| `client.AutomationsAPI.ApproveAutomationApproval(ctx)` | Approve an approval request |
| `client.AutomationsAPI.BacktestAutomation(ctx)` | Backtest a saved automation |
| `client.AutomationsAPI.BacktestAutomationDraft(ctx)` | Backtest an unsaved automation |
| `client.AutomationsAPI.InstallAutomationTemplate(ctx)` | Install an automation template |
| `client.AutomationsAPI.InstallSharedAutomationTemplate(ctx)` | Install a shared automation template |
| `client.AutomationsAPI.InstallZernioAutomationTemplate(ctx)` | Install a Zernio automation template |
| `client.AutomationsAPI.PauseAutomation(ctx)` | Turn an automation off |
| `client.AutomationsAPI.PreviewAutomation(ctx)` | Preview a saved automation |
| `client.AutomationsAPI.PreviewAutomationDraft(ctx)` | Preview an unsaved automation |
| `client.AutomationsAPI.RejectAutomationApproval(ctx)` | Reject an approval request |
| `client.AutomationsAPI.SetAiProviderKey(ctx)` | Set an AI provider key |
| `client.AutomationsAPI.TakeOverAutomation(ctx)` | Take over an automation |
| `client.AutomationsAPI.TestAutomation(ctx)` | Test an automation on a sample event |

### Blogs
| Method | Description |
|--------|-------------|
| `client.BlogsAPI.ListBlogArticles(ctx)` | List blog articles |
| `client.BlogsAPI.ListBlogs(ctx)` | List blogs |
| `client.BlogsAPI.CreateBlog(ctx)` | Create a blog |
| `client.BlogsAPI.CreateBlogArticle(ctx)` | Create a blog article |
| `client.BlogsAPI.GetBlog(ctx)` | Get a blog |
| `client.BlogsAPI.GetBlogArticle(ctx)` | Get a blog article |
| `client.BlogsAPI.UpdateBlog(ctx)` | Update a blog |
| `client.BlogsAPI.UpdateBlogArticle(ctx)` | Update a blog article |
| `client.BlogsAPI.DeleteBlog(ctx)` | Delete a blog |
| `client.BlogsAPI.DeleteBlogArticle(ctx)` | Delete a blog article |

### Branded Calling
| Method | Description |
|--------|-------------|
| `client.BrandedCallingAPI.ListBrandedCallingCallReasons(ctx)` | List pre-approved call reasons |
| `client.BrandedCallingAPI.ListBrandedCallingEnterprises(ctx)` | List registered businesses |
| `client.BrandedCallingAPI.ListBrandedCallingIdentities(ctx)` | List caller identities |
| `client.BrandedCallingAPI.ListBrandedCallingIdentityNumbers(ctx)` | List the numbers on a caller identity |
| `client.BrandedCallingAPI.CreateBrandedCallingEnterprise(ctx)` | Register a business for Branded Calling |
| `client.BrandedCallingAPI.CreateBrandedCallingIdentity(ctx)` | Create a caller identity |
| `client.BrandedCallingAPI.GetBrandedCallingEnterprise(ctx)` | Get a registered business |
| `client.BrandedCallingAPI.GetBrandedCallingIdentity(ctx)` | Get a caller identity |
| `client.BrandedCallingAPI.UpdateBrandedCallingIdentity(ctx)` | Edit or resubmit a caller identity |
| `client.BrandedCallingAPI.DeleteBrandedCallingEnterprise(ctx)` | Delete a registered business |
| `client.BrandedCallingAPI.DeleteBrandedCallingIdentity(ctx)` | Delete a caller identity |
| `client.BrandedCallingAPI.AttachBrandedCallingNumbers(ctx)` | Attach numbers to a verified identity |
| `client.BrandedCallingAPI.ConfirmBrandedCallingAuthorizerEmail(ctx)` | Confirm the authorizer's code |
| `client.BrandedCallingAPI.DetachBrandedCallingNumbers(ctx)` | Detach numbers from an identity |
| `client.BrandedCallingAPI.PreflightBrandedCallingIdentity(ctx)` | Dry-run a caller identity before creating it |
| `client.BrandedCallingAPI.ResendBrandedCallingAuthorizerCode(ctx)` | Resend the authorizer's code |
| `client.BrandedCallingAPI.ShareBrandedCallingIdentityForm(ctx)` | Create a caller identity share link |

### Broadcasts
| Method | Description |
|--------|-------------|
| `client.BroadcastsAPI.ListBroadcastRecipients(ctx)` | List broadcast recipients |
| `client.BroadcastsAPI.ListBroadcasts(ctx)` | List broadcasts |
| `client.BroadcastsAPI.CreateBroadcast(ctx)` | Create broadcast draft |
| `client.BroadcastsAPI.GetBroadcast(ctx)` | Get broadcast details |
| `client.BroadcastsAPI.UpdateBroadcast(ctx)` | Update broadcast |
| `client.BroadcastsAPI.DeleteBroadcast(ctx)` | Delete broadcast |
| `client.BroadcastsAPI.AddBroadcastRecipients(ctx)` | Add recipients to a broadcast |
| `client.BroadcastsAPI.CancelBroadcast(ctx)` | Cancel broadcast |
| `client.BroadcastsAPI.ScheduleBroadcast(ctx)` | Schedule broadcast for later |
| `client.BroadcastsAPI.SendBroadcast(ctx)` | Send broadcast now |

### Business Agent
| Method | Description |
|--------|-------------|
| `client.BusinessAgentAPI.ListBusinessAgentAllowlist(ctx)` | List allowlisted consumers |
| `client.BusinessAgentAPI.ListBusinessAgentConnectorTools(ctx)` | List connector tools |
| `client.BusinessAgentAPI.ListBusinessAgentConnectors(ctx)` | List connectors |
| `client.BusinessAgentAPI.ListBusinessAgentFaqs(ctx)` | List FAQs |
| `client.BusinessAgentAPI.ListBusinessAgentFiles(ctx)` | List knowledge files |
| `client.BusinessAgentAPI.ListBusinessAgentSettings(ctx)` | List agent settings |
| `client.BusinessAgentAPI.ListBusinessAgentSkills(ctx)` | List skills |
| `client.BusinessAgentAPI.ListBusinessAgentUiSkills(ctx)` | List UI skills |
| `client.BusinessAgentAPI.ListBusinessAgentWebsites(ctx)` | List crawled websites |
| `client.BusinessAgentAPI.CreateBusinessAgentConnector(ctx)` | Create a connector |
| `client.BusinessAgentAPI.CreateBusinessAgentConnectorTool(ctx)` | Create a connector tool |
| `client.BusinessAgentAPI.CreateBusinessAgentFaq(ctx)` | Create a FAQ |
| `client.BusinessAgentAPI.CreateBusinessAgentSkill(ctx)` | Create a skill |
| `client.BusinessAgentAPI.CreateBusinessAgentUiSkill(ctx)` | Create a UI skill |
| `client.BusinessAgentAPI.GetBusinessAgentBudget(ctx)` | Get usage budgets |
| `client.BusinessAgentAPI.GetBusinessAgentBusinessInformation(ctx)` | Get business information |
| `client.BusinessAgentAPI.GetBusinessAgentConnector(ctx)` | Get a connector |
| `client.BusinessAgentAPI.GetBusinessAgentConnectorLogs(ctx)` | Get connector failure logs |
| `client.BusinessAgentAPI.GetBusinessAgentConnectorTool(ctx)` | Get a connector tool |
| `client.BusinessAgentAPI.GetBusinessAgentEvent(ctx)` | Get a business event status |
| `client.BusinessAgentAPI.GetBusinessAgentFaq(ctx)` | Get a FAQ |
| `client.BusinessAgentAPI.GetBusinessAgentFile(ctx)` | Get a knowledge file |
| `client.BusinessAgentAPI.GetBusinessAgentSkill(ctx)` | Get a skill |
| `client.BusinessAgentAPI.GetBusinessAgentStatus(ctx)` | Get agent setup status |
| `client.BusinessAgentAPI.GetBusinessAgentUiSkill(ctx)` | Get a UI skill |
| `client.BusinessAgentAPI.GetBusinessAgentWebsite(ctx)` | Get a crawled website |
| `client.BusinessAgentAPI.UpdateBusinessAgentConnector(ctx)` | Update a connector |
| `client.BusinessAgentAPI.UpdateBusinessAgentConnectorTool(ctx)` | Update a connector tool |
| `client.BusinessAgentAPI.UpdateBusinessAgentFaq(ctx)` | Update a FAQ |
| `client.BusinessAgentAPI.UpdateBusinessAgentSettings(ctx)` | Update agent settings |
| `client.BusinessAgentAPI.UpdateBusinessAgentSkill(ctx)` | Update a skill |
| `client.BusinessAgentAPI.UpdateBusinessAgentUiSkill(ctx)` | Update a UI skill |
| `client.BusinessAgentAPI.UpdateBusinessAgentWebsite(ctx)` | Update a crawled website |
| `client.BusinessAgentAPI.DeleteBusinessAgentConnector(ctx)` | Delete a connector |
| `client.BusinessAgentAPI.DeleteBusinessAgentConnectorTool(ctx)` | Delete a connector tool |
| `client.BusinessAgentAPI.DeleteBusinessAgentFaq(ctx)` | Delete a FAQ |
| `client.BusinessAgentAPI.DeleteBusinessAgentFile(ctx)` | Delete a knowledge file |
| `client.BusinessAgentAPI.DeleteBusinessAgentSkill(ctx)` | Delete a skill |
| `client.BusinessAgentAPI.DeleteBusinessAgentUiSkill(ctx)` | Delete a UI skill |
| `client.BusinessAgentAPI.DeleteBusinessAgentWebsite(ctx)` | Remove a crawled website |
| `client.BusinessAgentAPI.AddBusinessAgentAllowlistEntry(ctx)` | Allowlist a consumer |
| `client.BusinessAgentAPI.AddBusinessAgentWebsite(ctx)` | Add a website to crawl |
| `client.BusinessAgentAPI.OnboardBusinessAgent(ctx)` | Create the agent |
| `client.BusinessAgentAPI.ReadBusinessAgentEvals(ctx)` | Read evaluation data |
| `client.BusinessAgentAPI.RefreshBusinessAgentConnectorTools(ctx)` | Refresh MCP connector tools |
| `client.BusinessAgentAPI.RemoveBusinessAgentAllowlistEntry(ctx)` | Remove an allowlisted consumer |
| `client.BusinessAgentAPI.ReplaceBusinessAgentBudget(ctx)` | Replace usage budgets |
| `client.BusinessAgentAPI.ReplaceBusinessAgentBusinessInformation(ctx)` | Replace business information |
| `client.BusinessAgentAPI.ResetBusinessAgentBusinessInformation(ctx)` | Reset business information |
| `client.BusinessAgentAPI.RunBusinessAgentConnectorTool(ctx)` | Run a connector tool once |
| `client.BusinessAgentAPI.SendBusinessAgentEvent(ctx)` | Send a business event |
| `client.BusinessAgentAPI.SendBusinessAgentTestMessage(ctx)` | Send a test message |
| `client.BusinessAgentAPI.SetBusinessAgentConnectorCredentials(ctx)` | Set connector credentials |
| `client.BusinessAgentAPI.StartBusinessAgentEvalRun(ctx)` | Start an evaluation run |
| `client.BusinessAgentAPI.UploadBusinessAgentFile(ctx)` | Upload a knowledge file |

### CRM
| Method | Description |
|--------|-------------|
| `client.CRMAPI.ListCrmDeals(ctx)` | List CRM deals |
| `client.CRMAPI.ListCrmOwners(ctx)` | List CRM owners |
| `client.CRMAPI.CreateCrmActivity(ctx)` | Log a CRM activity |
| `client.CRMAPI.CreateCrmContact(ctx)` | Create a CRM contact |
| `client.CRMAPI.GetCrmContact(ctx)` | Get a CRM contact |
| `client.CRMAPI.GetCrmDeal(ctx)` | Get a CRM deal |
| `client.CRMAPI.UpdateCrmContact(ctx)` | Update a CRM contact |
| `client.CRMAPI.UpdateCrmDeal(ctx)` | Update a CRM deal |
| `client.CRMAPI.SearchCrmContacts(ctx)` | Search CRM contacts |

### Calendar
| Method | Description |
|--------|-------------|
| `client.CalendarAPI.ListCalendarEventInstances(ctx)` | List the occurrences of a recurring event |
| `client.CalendarAPI.ListCalendarEvents(ctx)` | List events in a window |
| `client.CalendarAPI.ListCalendars(ctx)` | List calendars |
| `client.CalendarAPI.CreateCalendarEvent(ctx)` | Create an event |
| `client.CalendarAPI.GetCalendarEvent(ctx)` | Get an event |
| `client.CalendarAPI.UpdateCalendarEvent(ctx)` | Update an event |
| `client.CalendarAPI.DeleteCalendarEvent(ctx)` | Delete an event |
| `client.CalendarAPI.CalendarAvailability(ctx)` | Find meeting slots across accounts |
| `client.CalendarAPI.CalendarFreeBusy(ctx)` | Busy blocks for one or more accounts |
| `client.CalendarAPI.RsvpCalendarEvent(ctx)` | Respond to an invitation |

### Calls
| Method | Description |
|--------|-------------|
| `client.CallsAPI.ListCalls(ctx)` | List all calls (unified history) |
| `client.CallsAPI.GetCall(ctx)` | Get a call (any channel) |
| `client.CallsAPI.GetCallRecording(ctx)` | Get a call recording |

### Changelog
| Method | Description |
|--------|-------------|
| `client.ChangelogAPI.ListChangelog(ctx)` | List API changelog entries |

### Comment Automations
| Method | Description |
|--------|-------------|
| `client.CommentAutomationsAPI.ListCommentAutomationLogs(ctx)` | List automation logs |
| `client.CommentAutomationsAPI.ListCommentAutomations(ctx)` | List comment-to-DM automations |
| `client.CommentAutomationsAPI.CreateCommentAutomation(ctx)` | Create comment-to-DM automation |
| `client.CommentAutomationsAPI.GetCommentAutomation(ctx)` | Get automation details |
| `client.CommentAutomationsAPI.GetCommentLinkTracking(ctx)` | Get comment-to-DM link tracking |
| `client.CommentAutomationsAPI.UpdateCommentAutomation(ctx)` | Update automation settings |
| `client.CommentAutomationsAPI.UpdateCommentLinkTracking(ctx)` | Turn comment-to-DM link tracking on or off |
| `client.CommentAutomationsAPI.DeleteCommentAutomation(ctx)` | Delete automation |

### Comments (Inbox)
| Method | Description |
|--------|-------------|
| `client.CommentsAPI.ListInboxComments(ctx)` | List commented posts |
| `client.CommentsAPI.GetInboxPostComments(ctx)` | Get post comments |
| `client.CommentsAPI.DeleteInboxComment(ctx)` | Delete comment |
| `client.CommentsAPI.EditInboxComment(ctx)` | Edit comment |
| `client.CommentsAPI.HideInboxComment(ctx)` | Hide comment |
| `client.CommentsAPI.LikeInboxComment(ctx)` | Like comment |
| `client.CommentsAPI.LikePost(ctx)` | Like post |
| `client.CommentsAPI.PinInboxComment(ctx)` | Pin comment |
| `client.CommentsAPI.ReplyToInboxPost(ctx)` | Reply to comment |
| `client.CommentsAPI.SendPrivateReplyToComment(ctx)` | Send private reply |
| `client.CommentsAPI.SetCommentModeration(ctx)` | Set comment moderation status |
| `client.CommentsAPI.UnhideInboxComment(ctx)` | Unhide comment |
| `client.CommentsAPI.UnlikeInboxComment(ctx)` | Unlike comment |
| `client.CommentsAPI.UnlikePost(ctx)` | Unlike post |
| `client.CommentsAPI.UnpinInboxComment(ctx)` | Unpin comment |

### Commerce
| Method | Description |
|--------|-------------|
| `client.CommerceAPI.ListCommerceCatalogSyncs(ctx)` | List catalog syncs |
| `client.CommerceAPI.ListCommerceChannels(ctx)` | List sales channels |
| `client.CommerceAPI.ListCommerceCollectionMetafields(ctx)` | List collection metafields |
| `client.CommerceAPI.ListCommerceCollections(ctx)` | List collections |
| `client.CommerceAPI.ListCommerceCustomers(ctx)` | List customers |
| `client.CommerceAPI.ListCommerceDiscounts(ctx)` | List discounts |
| `client.CommerceAPI.ListCommerceInventory(ctx)` | Get a product's stock |
| `client.CommerceAPI.ListCommerceLocations(ctx)` | List locations |
| `client.CommerceAPI.ListCommerceMarkets(ctx)` | List markets |
| `client.CommerceAPI.ListCommerceMenus(ctx)` | List navigation menus |
| `client.CommerceAPI.ListCommerceMetaobjectDefinitions(ctx)` | List metaobject definitions |
| `client.CommerceAPI.ListCommerceMetaobjects(ctx)` | List metaobjects of a type |
| `client.CommerceAPI.ListCommerceOrders(ctx)` | List orders |
| `client.CommerceAPI.ListCommercePages(ctx)` | List pages |
| `client.CommerceAPI.ListCommercePriceLists(ctx)` | List price lists |
| `client.CommerceAPI.ListCommerceProductMetafields(ctx)` | List product metafields |
| `client.CommerceAPI.ListCommerceProducts(ctx)` | List products |
| `client.CommerceAPI.ListCommerceRedirects(ctx)` | List URL redirects |
| `client.CommerceAPI.CreateCommerceCatalogSync(ctx)` | Sync a store into a Meta catalog |
| `client.CommerceAPI.CreateCommerceCollection(ctx)` | Create a collection |
| `client.CommerceAPI.CreateCommerceDiscount(ctx)` | Create a discount |
| `client.CommerceAPI.CreateCommerceDraftOrder(ctx)` | Create a draft order |
| `client.CommerceAPI.CreateCommerceMenu(ctx)` | Create a navigation menu |
| `client.CommerceAPI.CreateCommerceMetaobject(ctx)` | Create a metaobject |
| `client.CommerceAPI.CreateCommerceOrderEdit(ctx)` | Edit an order |
| `client.CommerceAPI.CreateCommercePage(ctx)` | Create a page |
| `client.CommerceAPI.CreateCommerceProduct(ctx)` | Create a product |
| `client.CommerceAPI.CreateCommerceProductOptions(ctx)` | Add options |
| `client.CommerceAPI.CreateCommerceProductVariants(ctx)` | Add variants |
| `client.CommerceAPI.CreateCommerceRedirect(ctx)` | Create a URL redirect |
| `client.CommerceAPI.CreateCommerceRefund(ctx)` | Refund an order |
| `client.CommerceAPI.GetCommerceCatalogSync(ctx)` | Get a catalog sync |
| `client.CommerceAPI.GetCommerceCollection(ctx)` | Get a collection |
| `client.CommerceAPI.GetCommerceCustomer(ctx)` | Get a customer |
| `client.CommerceAPI.GetCommerceDiscount(ctx)` | Get a discount |
| `client.CommerceAPI.GetCommerceDraftOrder(ctx)` | Get a draft order |
| `client.CommerceAPI.GetCommerceMenu(ctx)` | Get a navigation menu |
| `client.CommerceAPI.GetCommerceMetaobject(ctx)` | Get a metaobject |
| `client.CommerceAPI.GetCommerceOrder(ctx)` | Get an order |
| `client.CommerceAPI.GetCommercePage(ctx)` | Get a page |
| `client.CommerceAPI.GetCommerceProduct(ctx)` | Get a product |
| `client.CommerceAPI.GetCommerceStore(ctx)` | Get a store |
| `client.CommerceAPI.UpdateCommerceCollection(ctx)` | Update a collection |
| `client.CommerceAPI.UpdateCommerceDiscount(ctx)` | Update a discount |
| `client.CommerceAPI.UpdateCommerceMenu(ctx)` | Replace a navigation menu |
| `client.CommerceAPI.UpdateCommerceMetaobject(ctx)` | Update a metaobject |
| `client.CommerceAPI.UpdateCommerceOrder(ctx)` | Update an order's shipping address |
| `client.CommerceAPI.UpdateCommercePage(ctx)` | Update a page |
| `client.CommerceAPI.UpdateCommerceProduct(ctx)` | Update a product |
| `client.CommerceAPI.UpdateCommerceProductPrices(ctx)` | Update variant prices |
| `client.CommerceAPI.UpdateCommerceRedirect(ctx)` | Update a URL redirect |
| `client.CommerceAPI.DeleteCommerceCatalogSync(ctx)` | Stop a catalog sync |
| `client.CommerceAPI.DeleteCommerceCollection(ctx)` | Delete a collection |
| `client.CommerceAPI.DeleteCommerceCollectionMetafields(ctx)` | Delete collection metafields |
| `client.CommerceAPI.DeleteCommerceDiscount(ctx)` | Delete a discount |
| `client.CommerceAPI.DeleteCommerceMarketingActivity(ctx)` | Delete a marketing activity |
| `client.CommerceAPI.DeleteCommerceMenu(ctx)` | Delete a navigation menu |
| `client.CommerceAPI.DeleteCommerceMetaobject(ctx)` | Delete a metaobject |
| `client.CommerceAPI.DeleteCommercePage(ctx)` | Delete a page |
| `client.CommerceAPI.DeleteCommercePriceListPrices(ctx)` | Remove fixed prices |
| `client.CommerceAPI.DeleteCommerceProductMetafields(ctx)` | Delete product metafields |
| `client.CommerceAPI.DeleteCommerceProductOptions(ctx)` | Delete options |
| `client.CommerceAPI.DeleteCommerceProductVariants(ctx)` | Delete variants |
| `client.CommerceAPI.DeleteCommerceRedirect(ctx)` | Delete a URL redirect |
| `client.CommerceAPI.AddCommerceDiscountCodes(ctx)` | Add codes to a discount |
| `client.CommerceAPI.AddCommerceMarketingEngagement(ctx)` | Report daily engagement |
| `client.CommerceAPI.AddCommerceProductImages(ctx)` | Add images |
| `client.CommerceAPI.CancelCommerceOrder(ctx)` | Cancel an order |
| `client.CommerceAPI.ChangeCommerceCollectionChannels(ctx)` | Publish or unpublish a collection |
| `client.CommerceAPI.ChangeCommerceCollectionProducts(ctx)` | Add or remove products in a collection |
| `client.CommerceAPI.ChangeCommerceInventory(ctx)` | Set or adjust stock |
| `client.CommerceAPI.ChangeCommerceProductChannels(ctx)` | Publish or unpublish a product |
| `client.CommerceAPI.ChangeCommerceProductState(ctx)` | Activate, deactivate, archive or delete products |
| `client.CommerceAPI.ChangeCommerceProductTags(ctx)` | Add or remove tags in bulk |
| `client.CommerceAPI.DuplicateCommerceProduct(ctx)` | Duplicate a product |
| `client.CommerceAPI.RemoveCommerceProductImages(ctx)` | Remove images |
| `client.CommerceAPI.ReorderCommerceCollectionProducts(ctx)` | Reorder products in a collection |
| `client.CommerceAPI.ReorderCommerceProductImages(ctx)` | Reorder images |
| `client.CommerceAPI.RunCommerceCatalogSync(ctx)` | Run a catalog sync now |
| `client.CommerceAPI.SendCommerceDraftOrderInvoice(ctx)` | Send a draft order invoice |
| `client.CommerceAPI.SetCommerceCollectionMetafields(ctx)` | Set collection metafields |
| `client.CommerceAPI.SetCommerceDiscountActive(ctx)` | Activate or deactivate a discount |
| `client.CommerceAPI.SetCommercePriceListPrices(ctx)` | Set fixed prices |
| `client.CommerceAPI.SetCommerceProductMetafields(ctx)` | Set product metafields |
| `client.CommerceAPI.UpsertCommerceMarketingActivity(ctx)` | Record a marketing activity |

### Connected Apps
| Method | Description |
|--------|-------------|
| `client.ConnectedAppsAPI.ListConnectedApps(ctx)` | List connected apps |
| `client.ConnectedAppsAPI.RevokeConnectedApp(ctx)` | Revoke connected app |

### Contacts
| Method | Description |
|--------|-------------|
| `client.ContactsAPI.ListContactGroups(ctx)` | List contact groups |
| `client.ContactsAPI.ListContacts(ctx)` | List contacts |
| `client.ContactsAPI.BulkCreateContacts(ctx)` | Bulk create contacts |
| `client.ContactsAPI.CreateContact(ctx)` | Create contact |
| `client.ContactsAPI.GetContact(ctx)` | Get contact |
| `client.ContactsAPI.GetContactChannels(ctx)` | List channels for a contact |
| `client.ContactsAPI.UpdateContact(ctx)` | Update contact |
| `client.ContactsAPI.DeleteContact(ctx)` | Delete contact |
| `client.ContactsAPI.AutocompleteContacts(ctx)` | Search people |

### Content Retention
| Method | Description |
|--------|-------------|
| `client.ContentRetentionAPI.GetContentRetention(ctx)` | Get content retention mode |
| `client.ContentRetentionAPI.UpdateContentRetention(ctx)` | Turn zero content retention on or off |

### Conversion Audit
| Method | Description |
|--------|-------------|
| `client.ConversionAuditAPI.ListConversionAuditMonitors(ctx)` | List watched domains |
| `client.ConversionAuditAPI.CreateConversionAuditMonitor(ctx)` | Watch a domain |
| `client.ConversionAuditAPI.GetLatestConversionAudit(ctx)` | Get a host's latest stored conversion audit |
| `client.ConversionAuditAPI.GetMetaConversionAudit(ctx)` | Audit a connected Meta pixel from inside Events Manager |
| `client.ConversionAuditAPI.DeleteConversionAuditMonitor(ctx)` | Stop watching a domain |
| `client.ConversionAuditAPI.AuditConversionTracking(ctx)` | Audit a site's ad conversion tracking |

### Conversions
| Method | Description |
|--------|-------------|
| `client.ConversionsAPI.ListAdConversionAssociations(ctx)` | List associated campaigns |
| `client.ConversionsAPI.ListAdConversionDestinations(ctx)` | List conversion destinations |
| `client.ConversionsAPI.ListAdConversionGoals(ctx)` | List account conversion goals |
| `client.ConversionsAPI.ListAdCustomConversions(ctx)` | List custom conversions |
| `client.ConversionsAPI.ListConversionActions(ctx)` | List conversion actions |
| `client.ConversionsAPI.ListConversionAssociations(ctx)` | List associated campaigns |
| `client.ConversionsAPI.ListConversionDestinations(ctx)` | List conversion destinations |
| `client.ConversionsAPI.ListCustomConversionGoals(ctx)` | List custom conversion goals |
| `client.ConversionsAPI.ListEventDestinations(ctx)` | List event destinations |
| `client.ConversionsAPI.ListEventNames(ctx)` | List stored event names |
| `client.ConversionsAPI.ListEvents(ctx)` | List stored events |
| `client.ConversionsAPI.ListForwardingRules(ctx)` | List forwarding rules |
| `client.ConversionsAPI.ListTagManagerContainers(ctx)` | List Google Tag Manager containers |
| `client.ConversionsAPI.ListTrackingSiteAdAccounts(ctx)` | List a profile's ad accounts that can receive conversions |
| `client.ConversionsAPI.ListTrackingSiteAdClicks(ctx)` | List a tracking site's ad clicks by platform |
| `client.ConversionsAPI.ListTrackingSiteRecentHits(ctx)` | List a tracking site's latest hits |
| `client.ConversionsAPI.ListTrackingSiteSeenEvents(ctx)` | List unmapped events seen on a tracking site |
| `client.ConversionsAPI.ListTrackingSites(ctx)` | List tracking sites |
| `client.ConversionsAPI.CreateAdConversionDestination(ctx)` | Create a conversion destination |
| `client.ConversionsAPI.CreateAdCustomConversion(ctx)` | Create custom conversion |
| `client.ConversionsAPI.CreateConversionAction(ctx)` | Create conversion action |
| `client.ConversionsAPI.CreateConversionDestination(ctx)` | Create a conversion destination |
| `client.ConversionsAPI.CreateCustomConversionGoal(ctx)` | Create a custom conversion goal |
| `client.ConversionsAPI.CreateEventDestination(ctx)` | Add an event destination |
| `client.ConversionsAPI.CreateFacebookDataset(ctx)` | Get the Page dataset for Messenger events |
| `client.ConversionsAPI.CreateForwardingRule(ctx)` | Add a forwarding rule |
| `client.ConversionsAPI.CreateTrackingSite(ctx)` | Turn on server-side tracking for a website |
| `client.ConversionsAPI.GetAdConversionDestination(ctx)` | Get a conversion destination |
| `client.ConversionsAPI.GetAdConversionMetrics(ctx)` | Get attribution metrics |
| `client.ConversionsAPI.GetConversionDestination(ctx)` | Get a conversion destination |
| `client.ConversionsAPI.GetConversionMetrics(ctx)` | Get attribution metrics |
| `client.ConversionsAPI.GetConversionPaths(ctx)` | List the touch paths that lead to conversions |
| `client.ConversionsAPI.GetConversionsQuality(ctx)` | Get Event Match Quality |
| `client.ConversionsAPI.GetEvent(ctx)` | Get one stored event and its deliveries |
| `client.ConversionsAPI.GetEventsAccuracy(ctx)` | Get delivery accuracy per destination |
| `client.ConversionsAPI.GetEventsOverview(ctx)` | Get today's tracking overview |
| `client.ConversionsAPI.GetEventsOverviewDaily(ctx)` | Get daily tracking figures |
| `client.ConversionsAPI.GetLtvCohorts(ctx)` | Get buyer cohorts by first purchase month and first channel |
| `client.ConversionsAPI.GetSurveyAnswers(ctx)` | Get post-purchase survey answers |
| `client.ConversionsAPI.GetTrackingSite(ctx)` | Get a tracking site |
| `client.ConversionsAPI.GetTrackingSiteDnsSetup(ctx)` | Get a one-click DNS setup link for a tracking site |
| `client.ConversionsAPI.UpdateAdConversionDestination(ctx)` | Update a conversion destination |
| `client.ConversionsAPI.UpdateAdConversionGoals(ctx)` | Update account conversion goals |
| `client.ConversionsAPI.UpdateConversionAction(ctx)` | Update a conversion action's settings |
| `client.ConversionsAPI.UpdateConversionDestination(ctx)` | Update a conversion destination |
| `client.ConversionsAPI.UpdateCustomConversionGoal(ctx)` | Update a custom conversion goal |
| `client.ConversionsAPI.UpdateForwardingRule(ctx)` | Update a forwarding rule |
| `client.ConversionsAPI.UpdateTrackingSite(ctx)` | Update a tracking site |
| `client.ConversionsAPI.DeleteAdConversionDestination(ctx)` | Delete a conversion destination |
| `client.ConversionsAPI.DeleteConversionDestination(ctx)` | Delete a conversion destination |
| `client.ConversionsAPI.DeleteEventDestination(ctx)` | Remove an event destination |
| `client.ConversionsAPI.DeleteForwardingRule(ctx)` | Remove a forwarding rule |
| `client.ConversionsAPI.DeleteTrackingSite(ctx)` | Delete a tracking site |
| `client.ConversionsAPI.AddAdConversionAssociations(ctx)` | Associate campaigns |
| `client.ConversionsAPI.AddConversionAssociations(ctx)` | Associate campaigns |
| `client.ConversionsAPI.AdjustConversions(ctx)` | Adjust uploaded conversions |
| `client.ConversionsAPI.CheckTrackingSiteHostname(ctx)` | Check a tracking site's custom subdomain now |
| `client.ConversionsAPI.CheckTrackingSiteProxy(ctx)` | Check a tracking site's own-domain path |
| `client.ConversionsAPI.CheckTrackingSiteTag(ctx)` | Check the tag on a tracking site's homepage |
| `client.ConversionsAPI.InstallTrackingSiteWithTagManager(ctx)` | Install a tracking site's tag through Google Tag Manager |
| `client.ConversionsAPI.LinkTrackingSiteAdAccount(ctx)` | Send a profile's conversions to an ad account |
| `client.ConversionsAPI.RemoveAdConversionAssociations(ctx)` | Remove associated campaigns |
| `client.ConversionsAPI.RemoveConversionAssociations(ctx)` | Remove associated campaigns |
| `client.ConversionsAPI.RemoveCustomConversionGoal(ctx)` | Remove a custom conversion goal |
| `client.ConversionsAPI.RestateEvent(ctx)` | Change a stored event's value |
| `client.ConversionsAPI.RetractEvent(ctx)` | Retract a stored event |
| `client.ConversionsAPI.RetryTrackingSiteInstall(ctx)` | Retry a tracking site's tag install |
| `client.ConversionsAPI.RotateTrackingSiteKey(ctx)` | Rotate a tracking site's key |
| `client.ConversionsAPI.SendConversions(ctx)` | Send conversion events to one destination (legacy) |
| `client.ConversionsAPI.SendEvents(ctx)` | Send events to every destination |
| `client.ConversionsAPI.SendTrackingSiteInstallEmail(ctx)` | Email a tracking site's install line |
| `client.ConversionsAPI.TestCustomEndpoint(ctx)` | Send a test event to a custom endpoint |

### Creator Campaigns
| Method | Description |
|--------|-------------|
| `client.CreatorCampaignsAPI.ListCampaignDrafts(ctx)` | List campaign drafts |
| `client.CreatorCampaignsAPI.ListCampaignLedger(ctx)` | List campaign ledger |
| `client.CreatorCampaignsAPI.ListCampaignOrders(ctx)` | List campaign orders |
| `client.CreatorCampaignsAPI.ListCampaignParticipants(ctx)` | List campaign participants |
| `client.CreatorCampaignsAPI.ListCampaignPayables(ctx)` | List campaign payables |
| `client.CreatorCampaignsAPI.ListCampaignPayoutBatches(ctx)` | List payout batches |
| `client.CreatorCampaignsAPI.ListCampaignSamples(ctx)` | List campaign sample requests |
| `client.CreatorCampaignsAPI.ListCampaignSubmissions(ctx)` | List campaign submissions |
| `client.CreatorCampaignsAPI.ListCreatorCampaigns(ctx)` | List creator campaigns |
| `client.CreatorCampaignsAPI.CreateCampaignAdjustment(ctx)` | Create campaign adjustment |
| `client.CreatorCampaignsAPI.CreateCampaignInviteLink(ctx)` | Create campaign invite link |
| `client.CreatorCampaignsAPI.CreateCampaignParticipant(ctx)` | Invite campaign participant |
| `client.CreatorCampaignsAPI.CreateCampaignPayoutBatch(ctx)` | Pay creators with one card payment |
| `client.CreatorCampaignsAPI.CreateCreatorCampaign(ctx)` | Create creator campaign |
| `client.CreatorCampaignsAPI.GetCampaignAdResults(ctx)` | Get campaign ad results |
| `client.CreatorCampaignsAPI.GetCampaignDraft(ctx)` | Get campaign draft |
| `client.CreatorCampaignsAPI.GetCampaignParticipant(ctx)` | Get campaign participant |
| `client.CreatorCampaignsAPI.GetCampaignReport(ctx)` | Get campaign report |
| `client.CreatorCampaignsAPI.GetCampaignSubmission(ctx)` | Get campaign submission |
| `client.CreatorCampaignsAPI.GetCreatorCampaign(ctx)` | Get creator campaign |
| `client.CreatorCampaignsAPI.UpdateCreatorCampaign(ctx)` | Update creator campaign |
| `client.CreatorCampaignsAPI.ActivateCreatorCampaign(ctx)` | Activate creator campaign |
| `client.CreatorCampaignsAPI.ApproveCampaignDraft(ctx)` | Approve campaign draft |
| `client.CreatorCampaignsAPI.ApproveCampaignParticipant(ctx)` | Approve pending campaign participant |
| `client.CreatorCampaignsAPI.ApproveCampaignSample(ctx)` | Approve campaign sample request |
| `client.CreatorCampaignsAPI.ApproveCampaignSubmission(ctx)` | Approve campaign submission |
| `client.CreatorCampaignsAPI.CloseCreatorCampaign(ctx)` | Close creator campaign |
| `client.CreatorCampaignsAPI.DeclineCampaignSample(ctx)` | Decline campaign sample request |
| `client.CreatorCampaignsAPI.DenyCampaignParticipant(ctx)` | Deny pending campaign participant |
| `client.CreatorCampaignsAPI.LaunchCampaignAds(ctx)` | Launch campaign posts as ads |
| `client.CreatorCampaignsAPI.MoveCampaignParticipant(ctx)` | Move participant to another campaign |
| `client.CreatorCampaignsAPI.PauseCreatorCampaign(ctx)` | Pause creator campaign |
| `client.CreatorCampaignsAPI.PreviewCampaignPayoutBatch(ctx)` | Preview a payout batch |
| `client.CreatorCampaignsAPI.RaiseCreatorCampaignBudget(ctx)` | Raise creator campaign budget |
| `client.CreatorCampaignsAPI.ReinstateCampaignParticipant(ctx)` | Reinstate campaign participant |
| `client.CreatorCampaignsAPI.RejectCampaignDraft(ctx)` | Reject campaign draft |
| `client.CreatorCampaignsAPI.RejectCampaignSubmission(ctx)` | Reject campaign submission |
| `client.CreatorCampaignsAPI.RemoveCampaignParticipant(ctx)` | Remove campaign participant |
| `client.CreatorCampaignsAPI.ReopenCampaignSubmission(ctx)` | Reopen campaign submission |
| `client.CreatorCampaignsAPI.RequestCampaignDraftRevision(ctx)` | Request changes on a campaign draft |
| `client.CreatorCampaignsAPI.ResendCampaignParticipantInvite(ctx)` | Resend campaign participant invite |
| `client.CreatorCampaignsAPI.SettleCampaignParticipant(ctx)` | Settle campaign participant |
| `client.CreatorCampaignsAPI.ShipCampaignSample(ctx)` | Mark campaign sample shipped |
| `client.CreatorCampaignsAPI.SuspendCampaignParticipant(ctx)` | Suspend campaign participant |

### Creator Portal
| Method | Description |
|--------|-------------|
| `client.CreatorPortalAPI.CreateCreatorPayoutLogin(ctx)` | Open the creator's Stripe dashboard |
| `client.CreatorPortalAPI.GetCreatorPayoutStatement(ctx)` | Download a payout statement |
| `client.CreatorPortalAPI.GetCreatorPayouts(ctx)` | List a creator's earnings history |
| `client.CreatorPortalAPI.GetCreatorPortal(ctx)` | Read a creator invite or participant page |
| `client.CreatorPortalAPI.JoinCreatorCampaign(ctx)` | Join a campaign |
| `client.CreatorPortalAPI.PresignCreatorDraftUpload(ctx)` | Get an upload URL for a draft |
| `client.CreatorPortalAPI.RecoverCreatorPortalLinks(ctx)` | Email a creator their campaign links |
| `client.CreatorPortalAPI.RemoveCreatorAccount(ctx)` | Remove a connected account |
| `client.CreatorPortalAPI.RequestCreatorSample(ctx)` | Request a product sample |
| `client.CreatorPortalAPI.SetCreatorSparkCode(ctx)` | Set a post's Spark code |
| `client.CreatorPortalAPI.StartCreatorConnect(ctx)` | Start connecting a creator account |
| `client.CreatorPortalAPI.StartCreatorPayouts(ctx)` | Start payout onboarding |
| `client.CreatorPortalAPI.SubmitCreatorDraft(ctx)` | Submit a draft for review |
| `client.CreatorPortalAPI.SubmitCreatorPost(ctx)` | Submit a post |

### Custom Fields
| Method | Description |
|--------|-------------|
| `client.CustomFieldsAPI.ListCustomFields(ctx)` | List custom field definitions |
| `client.CustomFieldsAPI.CreateCustomField(ctx)` | Create custom field |
| `client.CustomFieldsAPI.UpdateCustomField(ctx)` | Update custom field |
| `client.CustomFieldsAPI.DeleteCustomField(ctx)` | Delete custom field |
| `client.CustomFieldsAPI.ClearContactFieldValue(ctx)` | Clear custom field value |
| `client.CustomFieldsAPI.SetContactFieldValue(ctx)` | Set custom field value |

### Discord
| Method | Description |
|--------|-------------|
| `client.DiscordAPI.ListDiscordGuildMembers(ctx)` | List Discord guild members |
| `client.DiscordAPI.ListDiscordGuildRoles(ctx)` | List Discord guild roles |
| `client.DiscordAPI.ListDiscordPinnedMessages(ctx)` | List pinned messages |
| `client.DiscordAPI.ListDiscordScheduledEvents(ctx)` | List Discord scheduled events |
| `client.DiscordAPI.CreateDiscordGuildRole(ctx)` | Create a Discord guild role |
| `client.DiscordAPI.CreateDiscordScheduledEvent(ctx)` | Create a Discord scheduled event |
| `client.DiscordAPI.CreateDiscordThread(ctx)` | Create a Discord public thread |
| `client.DiscordAPI.GetDiscordChannels(ctx)` | List Discord guild channels |
| `client.DiscordAPI.GetDiscordGuildMember(ctx)` | Get a Discord guild member |
| `client.DiscordAPI.GetDiscordScheduledEvent(ctx)` | Get a Discord scheduled event |
| `client.DiscordAPI.GetDiscordSettings(ctx)` | Get Discord account settings |
| `client.DiscordAPI.UpdateDiscordScheduledEvent(ctx)` | Update a Discord scheduled event |
| `client.DiscordAPI.UpdateDiscordSettings(ctx)` | Update Discord settings |
| `client.DiscordAPI.DeleteDiscordGuildRole(ctx)` | Delete a Discord guild role |
| `client.DiscordAPI.DeleteDiscordMessage(ctx)` | Delete a Discord channel message |
| `client.DiscordAPI.DeleteDiscordScheduledEvent(ctx)` | Delete a Discord scheduled event |
| `client.DiscordAPI.AddDiscordMemberRole(ctx)` | Assign a role to a guild member |
| `client.DiscordAPI.CrosspostDiscordMessage(ctx)` | Crosspost Discord message |
| `client.DiscordAPI.EditDiscordGuildRole(ctx)` | Edit a Discord guild role |
| `client.DiscordAPI.PinDiscordMessage(ctx)` | Pin a Discord message |
| `client.DiscordAPI.RemoveDiscordMemberRole(ctx)` | Remove a role from a guild member |
| `client.DiscordAPI.SearchDiscordGuildMembers(ctx)` | Search Discord guild members |
| `client.DiscordAPI.SendDiscordDirectMessage(ctx)` | Send a Discord Direct Message |
| `client.DiscordAPI.UnpinDiscordMessage(ctx)` | Unpin a Discord message |

### Email
| Method | Description |
|--------|-------------|
| `client.EmailAPI.ListEmailDrafts(ctx)` | List drafts |
| `client.EmailAPI.ListEmailFolders(ctx)` | List mailbox folders |
| `client.EmailAPI.ListEmailLabels(ctx)` | List labels |
| `client.EmailAPI.ListEmailMessages(ctx)` | List email messages |
| `client.EmailAPI.ListEmailSendAs(ctx)` | List send-as addresses |
| `client.EmailAPI.ListEmailSharedMailboxes(ctx)` | List shared mailboxes |
| `client.EmailAPI.ListEmailSignatures(ctx)` | List signatures |
| `client.EmailAPI.ListEmailThreads(ctx)` | List email threads |
| `client.EmailAPI.ListScheduledEmails(ctx)` | List scheduled emails |
| `client.EmailAPI.CreateEmailDraft(ctx)` | Create a draft |
| `client.EmailAPI.CreateEmailLabel(ctx)` | Create a label |
| `client.EmailAPI.CreateEmailSignature(ctx)` | Create a signature |
| `client.EmailAPI.CreateImapAccount(ctx)` | Connect an IMAP mailbox |
| `client.EmailAPI.GetEmailDraft(ctx)` | Get a draft |
| `client.EmailAPI.GetEmailMessage(ctx)` | Get an email message |
| `client.EmailAPI.GetEmailSignature(ctx)` | Get a signature |
| `client.EmailAPI.GetEmailThread(ctx)` | Get an email thread with its messages |
| `client.EmailAPI.GetScheduledEmail(ctx)` | Get a scheduled email |
| `client.EmailAPI.UpdateEmailDraft(ctx)` | Update a draft |
| `client.EmailAPI.UpdateEmailMessage(ctx)` | Mark read or starred, label, or move a message |
| `client.EmailAPI.UpdateEmailSignature(ctx)` | Update a signature |
| `client.EmailAPI.UpdateEmailThread(ctx)` | Update every message in a thread |
| `client.EmailAPI.DeleteEmailDraft(ctx)` | Delete a draft |
| `client.EmailAPI.DeleteEmailLabel(ctx)` | Delete a label |
| `client.EmailAPI.DeleteEmailSendAs(ctx)` | Remove a declared send-as address |
| `client.EmailAPI.DeleteEmailSignature(ctx)` | Delete a signature |
| `client.EmailAPI.AddEmailSharedMailbox(ctx)` | Add a shared mailbox |
| `client.EmailAPI.CancelScheduledEmail(ctx)` | Cancel a scheduled email |
| `client.EmailAPI.DeclareEmailSendAs(ctx)` | Declare a send-as address |
| `client.EmailAPI.DiscoverImapSettings(ctx)` | Find the mail settings for an address |
| `client.EmailAPI.DownloadEmailAttachment(ctx)` | Download an attachment |
| `client.EmailAPI.ForwardEmailMessage(ctx)` | Forward a message |
| `client.EmailAPI.ImportEmailSignatures(ctx)` | Import Gmail signatures |
| `client.EmailAPI.ReplyEmailMessage(ctx)` | Reply to a message |
| `client.EmailAPI.SendEmailDraft(ctx)` | Send a draft |
| `client.EmailAPI.SendEmailMessage(ctx)` | Send an email |
| `client.EmailAPI.TrashEmailMessage(ctx)` | Move a message to trash |

### Feedback
| Method | Description |
|--------|-------------|
| `client.FeedbackAPI.SubmitFeedback(ctx)` | Submit feedback |

### Files
| Method | Description |
|--------|-------------|
| `client.FilesAPI.ListFiles(ctx)` | List files in a folder or search the drive |
| `client.FilesAPI.CreateFilePickerSession(ctx)` | Create a hosted Google Picker session |
| `client.FilesAPI.CreateFolder(ctx)` | Create a folder |
| `client.FilesAPI.GetFile(ctx)` | Get a file or folder |
| `client.FilesAPI.GetFileShareLink(ctx)` | Get an anyone-with-the-link share link |
| `client.FilesAPI.UpdateFile(ctx)` | Rename or move a file |
| `client.FilesAPI.DownloadFile(ctx)` | Download a file |
| `client.FilesAPI.TrashFile(ctx)` | Move a file to the trash |
| `client.FilesAPI.UploadFile(ctx)` | Upload a file |

### GMB Attributes
| Method | Description |
|--------|-------------|
| `client.GMBAttributesAPI.GetGmbAttributeMetadata(ctx)` | Get attribute metadata |
| `client.GMBAttributesAPI.GetGoogleBusinessAttributes(ctx)` | Get attributes |
| `client.GMBAttributesAPI.UpdateGoogleBusinessAttributes(ctx)` | Update attributes |

### GMB Food Menus
| Method | Description |
|--------|-------------|
| `client.GMBFoodMenusAPI.GetGoogleBusinessFoodMenus(ctx)` | Get food menus |
| `client.GMBFoodMenusAPI.UpdateGoogleBusinessFoodMenus(ctx)` | Update food menus |

### GMB Location Details
| Method | Description |
|--------|-------------|
| `client.GMBLocationDetailsAPI.GetGoogleBusinessLocationDetails(ctx)` | Get location details |
| `client.GMBLocationDetailsAPI.UpdateGoogleBusinessLocationDetails(ctx)` | Update location details |

### GMB Media
| Method | Description |
|--------|-------------|
| `client.GMBMediaAPI.ListGoogleBusinessMedia(ctx)` | List media |
| `client.GMBMediaAPI.CreateGoogleBusinessMedia(ctx)` | Upload photo |
| `client.GMBMediaAPI.DeleteGoogleBusinessMedia(ctx)` | Delete photo |

### GMB Place Actions
| Method | Description |
|--------|-------------|
| `client.GMBPlaceActionsAPI.ListGoogleBusinessPlaceActions(ctx)` | List action links |
| `client.GMBPlaceActionsAPI.CreateGoogleBusinessPlaceAction(ctx)` | Create action link |
| `client.GMBPlaceActionsAPI.UpdateGoogleBusinessPlaceAction(ctx)` | Update action link |
| `client.GMBPlaceActionsAPI.DeleteGoogleBusinessPlaceAction(ctx)` | Delete action link |

### GMB Services
| Method | Description |
|--------|-------------|
| `client.GMBServicesAPI.GetGoogleBusinessServices(ctx)` | Get services |
| `client.GMBServicesAPI.UpdateGoogleBusinessServices(ctx)` | Replace services |

### GMB Verifications
| Method | Description |
|--------|-------------|
| `client.GMBVerificationsAPI.GetGoogleBusinessVerifications(ctx)` | Get verification state |
| `client.GMBVerificationsAPI.CompleteGoogleBusinessVerification(ctx)` | Complete a verification |
| `client.GMBVerificationsAPI.FetchGoogleBusinessVerificationOptions(ctx)` | Fetch verification options |
| `client.GMBVerificationsAPI.StartGoogleBusinessVerification(ctx)` | Start a verification |

### Inbox Analytics
| Method | Description |
|--------|-------------|
| `client.InboxAnalyticsAPI.ListInboxConversationAnalytics(ctx)` | List conversation analytics |
| `client.InboxAnalyticsAPI.GetInboxConversationAnalytics(ctx)` | Get conversation analytics |
| `client.InboxAnalyticsAPI.GetInboxHeatmap(ctx)` | Get day × hour heatmap |
| `client.InboxAnalyticsAPI.GetInboxResponseTime(ctx)` | Get inbox response-time stats |
| `client.InboxAnalyticsAPI.GetInboxSourceBreakdown(ctx)` | Get inbox source breakdown |
| `client.InboxAnalyticsAPI.GetInboxTopAccounts(ctx)` | Get top accounts by inbox volume |
| `client.InboxAnalyticsAPI.GetInboxVolume(ctx)` | Get inbox messaging volume |

### Instagram
| Method | Description |
|--------|-------------|
| `client.InstagramAPI.ListInstagramCollaborationInvites(ctx)` | List the collaboration invites an Instagram account received |
| `client.InstagramAPI.ListInstagramLiveMedia(ctx)` | List the live broadcasts of an Instagram account |
| `client.InstagramAPI.ListInstagramMediaCollaborators(ctx)` | List the collaborators of an Instagram post |
| `client.InstagramAPI.ListInstagramStories(ctx)` | List active Instagram stories |
| `client.InstagramAPI.ListInstagramTaggedMedia(ctx)` | List the posts an Instagram account is tagged in |
| `client.InstagramAPI.GetInstagramAudio(ctx)` | Get Instagram audio metadata |
| `client.InstagramAPI.GetInstagramBusinessDiscovery(ctx)` | Look up a public Instagram Business account |
| `client.InstagramAPI.GetInstagramMentionedComment(ctx)` | Get a comment that mentions an Instagram account |
| `client.InstagramAPI.GetInstagramMentionedMedia(ctx)` | Get a post that mentions an Instagram account in its caption |
| `client.InstagramAPI.GetInstagramPublishingLimit(ctx)` | Get Instagram publishing limit |
| `client.InstagramAPI.GetInstagramStoryInsights(ctx)` | Get Instagram story insights |
| `client.InstagramAPI.RespondToInstagramCollaborationInvite(ctx)` | Accept or decline an Instagram collaboration invite |
| `client.InstagramAPI.SearchInstagramAudio(ctx)` | Search Instagram audio |
| `client.InstagramAPI.SearchInstagramHashtag(ctx)` | Search public Instagram media by hashtag |

### Lead Gen
| Method | Description |
|--------|-------------|
| `client.LeadGenAPI.ListFormLeads(ctx)` | List leads for a single form |
| `client.LeadGenAPI.ListLeadForms(ctx)` | List lead forms |
| `client.LeadGenAPI.ListLeads(ctx)` | List submitted leads |
| `client.LeadGenAPI.CreateLead(ctx)` | Create a lead from your own form |
| `client.LeadGenAPI.CreateLeadForm(ctx)` | Create a lead form |
| `client.LeadGenAPI.CreateTestLead(ctx)` | Create a test lead |
| `client.LeadGenAPI.GetLeadForm(ctx)` | Get a lead form |
| `client.LeadGenAPI.UpdateLead(ctx)` | Update a lead's status |
| `client.LeadGenAPI.DeleteLead(ctx)` | Delete a Meta lead |
| `client.LeadGenAPI.DeleteTestLead(ctx)` | Delete a test lead |
| `client.LeadGenAPI.ArchiveLeadForm(ctx)` | Archive a lead form |
| `client.LeadGenAPI.CountLeads(ctx)` | Count leads by status |

### Ledger
| Method | Description |
|--------|-------------|
| `client.LedgerAPI.ListLedgerEntries(ctx)` | List ledger entries |
| `client.LedgerAPI.GetLedgerBalances(ctx)` | Get ledger balances |

### Mentions
| Method | Description |
|--------|-------------|
| `client.MentionsAPI.ListInboxMentions(ctx)` | List mentions |
| `client.MentionsAPI.ReplyToMention(ctx)` | Reply to a mention |

### Messages (Inbox)
| Method | Description |
|--------|-------------|
| `client.MessagesAPI.ListConversationLabels(ctx)` | List the labels on a conversation |
| `client.MessagesAPI.ListInboxConversations(ctx)` | List conversations |
| `client.MessagesAPI.ListInboxLabels(ctx)` | List the Page's conversation labels |
| `client.MessagesAPI.CreateInboxConversation(ctx)` | Create conversation |
| `client.MessagesAPI.CreateInboxLabel(ctx)` | Create a conversation label |
| `client.MessagesAPI.GetInboxConversation(ctx)` | Get conversation |
| `client.MessagesAPI.GetInboxConversationMessages(ctx)` | List messages |
| `client.MessagesAPI.GetInboxUnreadCount(ctx)` | Count unread conversations |
| `client.MessagesAPI.GetMessageAttachment(ctx)` | Resolve message attachment |
| `client.MessagesAPI.GetMessengerContact(ctx)` | Get a Messenger contact's language, time zone and gender |
| `client.MessagesAPI.UpdateInboxConversation(ctx)` | Update conversation status |
| `client.MessagesAPI.DeleteInboxConversation(ctx)` | Delete conversation |
| `client.MessagesAPI.DeleteInboxLabel(ctx)` | Delete a conversation label |
| `client.MessagesAPI.DeleteInboxMessage(ctx)` | Delete message |
| `client.MessagesAPI.AcceptConversationRequest(ctx)` | Accept a message request |
| `client.MessagesAPI.AddConversationLabel(ctx)` | Add a label to a conversation |
| `client.MessagesAPI.AddMessageReaction(ctx)` | Add reaction |
| `client.MessagesAPI.EditInboxMessage(ctx)` | Edit message |
| `client.MessagesAPI.MarkConversationRead(ctx)` | Mark a conversation as read |
| `client.MessagesAPI.RemoveConversationLabel(ctx)` | Remove a label from a conversation |
| `client.MessagesAPI.RemoveMessageReaction(ctx)` | Remove reaction |
| `client.MessagesAPI.SearchInboxConversations(ctx)` | Search conversations |
| `client.MessagesAPI.SendInboxMessage(ctx)` | Send message |
| `client.MessagesAPI.SendTypingIndicator(ctx)` | Send typing indicator |
| `client.MessagesAPI.SetConversationThreadControl(ctx)` | Change who answers a conversation (handover) |
| `client.MessagesAPI.UploadMediaDirect(ctx)` | Upload media file |

### Messaging Ads
| Method | Description |
|--------|-------------|
| `client.MessagingAdsAPI.ListAdPresets(ctx)` | List ad presets |
| `client.MessagingAdsAPI.CreateCallAd(ctx)` | Create Click-to-Call ad |
| `client.MessagingAdsAPI.CreateCtwaAd(ctx)` | Create CTWA ad (deprecated) |
| `client.MessagingAdsAPI.CreateMessagingAd(ctx)` | Create messaging ad |

### Metrics
| Method | Description |
|--------|-------------|
| `client.MetricsAPI.GetAccountMetrics(ctx)` | Read follower and post totals per account, platform or scope over time |
| `client.MetricsAPI.GetAdAccountMetrics(ctx)` | Read the uploaded results summed across ad accounts |
| `client.MetricsAPI.GetAdMetrics(ctx)` | Read ad metrics by id, or one ad day by day with breakdowns |
| `client.MetricsAPI.GetAdSetMetrics(ctx)` | Read the delivery metrics of ad sets over a window |
| `client.MetricsAPI.GetCampaignMetrics(ctx)` | Read the delivery metrics or the uploaded results of each campaign over a window |
| `client.MetricsAPI.GetInboxMetrics(ctx)` | Read message volume and response times |
| `client.MetricsAPI.GetInsightMetrics(ctx)` | Read live account or post insights from the platform |
| `client.MetricsAPI.GetMetricsCatalog(ctx)` | List the metrics, groupings and limits of each metrics endpoint |
| `client.MetricsAPI.GetPostMetrics(ctx)` | Read post metrics by id, day by day, as a list, or grouped |
| `client.MetricsAPI.QueryGoogleAds(ctx)` | Run a Google Ads Query Language search on one customer |
| `client.MetricsAPI.QueryGoogleAnalytics(ctx)` | Run a GA4 standard or realtime report on one property |
| `client.MetricsAPI.QueryMetaAds(ctx)` | Run a Meta Marketing API insights query on one ad account |
| `client.MetricsAPI.QueryTikTokAds(ctx)` | Run a TikTok Marketing API report on one advertiser |

### OAuth Server
| Method | Description |
|--------|-------------|
| `client.OAuthServerAPI.GetOAuthUserInfo(ctx)` | Get the signed-in user |
| `client.OAuthServerAPI.DeleteOAuthClient(ctx)` | Delete an OAuth client |
| `client.OAuthServerAPI.ExchangeOAuthToken(ctx)` | Exchange a code or refresh token |
| `client.OAuthServerAPI.RegisterOAuthClient(ctx)` | Register an OAuth client |
| `client.OAuthServerAPI.RevokeOAuthToken(ctx)` | Revoke a token |

### Phone Numbers
| Method | Description |
|--------|-------------|
| `client.PhoneNumbersAPI.ListPhoneNumberCountries(ctx)` | List offerable number countries |
| `client.PhoneNumbersAPI.ListPhoneNumberPortIns(ctx)` | List port-in orders |
| `client.PhoneNumbersAPI.ListPhoneNumberStockWatches(ctx)` | List stock watches |
| `client.PhoneNumbersAPI.ListPhoneNumbers(ctx)` | List phone numbers |
| `client.PhoneNumbersAPI.CreatePhoneNumberKycLink(ctx)` | Create a hosted KYC link |
| `client.PhoneNumbersAPI.CreatePhoneNumberPortIn(ctx)` | Port numbers in |
| `client.PhoneNumbersAPI.CreatePhoneNumberStockWatch(ctx)` | Watch an out-of-stock country |
| `client.PhoneNumbersAPI.GetPhoneNumber(ctx)` | Get phone number |
| `client.PhoneNumbersAPI.GetPhoneNumberClaim(ctx)` | Resolve a number claim |
| `client.PhoneNumbersAPI.GetPhoneNumberKycForm(ctx)` | Get KYC form spec |
| `client.PhoneNumbersAPI.GetPhoneNumberPortClaim(ctx)` | Resolve a port claim |
| `client.PhoneNumbersAPI.GetPhoneNumberPortInOrderRequirements(ctx)` | A port-in order's pending requirements |
| `client.PhoneNumbersAPI.GetPhoneNumberPortInRequirements(ctx)` | Country porting requirements |
| `client.PhoneNumbersAPI.GetPhoneNumberRemediation(ctx)` | Get declined requirements |
| `client.PhoneNumbersAPI.DeletePhoneNumberStockWatch(ctx)` | Stop watching a country |
| `client.PhoneNumbersAPI.CancelPhoneNumberPortIn(ctx)` | Cancel a port-in |
| `client.PhoneNumbersAPI.CheckPhoneNumberAvailability(ctx)` | Check country availability |
| `client.PhoneNumbersAPI.CheckPhoneNumberPortability(ctx)` | Check portability |
| `client.PhoneNumbersAPI.PurchasePhoneNumber(ctx)` | Purchase phone number |
| `client.PhoneNumbersAPI.ReleasePhoneNumber(ctx)` | Release phone number |
| `client.PhoneNumbersAPI.RemediatePhoneNumber(ctx)` | Resubmit a declined number |
| `client.PhoneNumbersAPI.ReplyToPhoneNumberReviewer(ctx)` | Reply to the regulatory reviewer |
| `client.PhoneNumbersAPI.RequestPhoneNumberWhatsAppCode(ctx)` | Request the WhatsApp verification code for a number |
| `client.PhoneNumbersAPI.RespondToPhoneNumberReviewer(ctx)` | Respond to the regulatory reviewer (message + corrections) |
| `client.PhoneNumbersAPI.ReviewPhoneNumberKycPacket(ctx)` | Pre-review a KYC packet |
| `client.PhoneNumbersAPI.SearchAvailablePhoneNumbers(ctx)` | Search available numbers |
| `client.PhoneNumbersAPI.SubmitPhoneNumberKyc(ctx)` | Submit KYC |
| `client.PhoneNumbersAPI.UploadPhoneNumberKycDocument(ctx)` | Upload a KYC document |
| `client.PhoneNumbersAPI.UploadPhoneNumberPortInDocument(ctx)` | Upload a porting document |
| `client.PhoneNumbersAPI.ValidatePhoneNumberKycAddress(ctx)` | Pre-validate KYC address |
| `client.PhoneNumbersAPI.ViewPhoneNumberKycDocument(ctx)` | View a KYC document on file |

### Product Catalogs
| Method | Description |
|--------|-------------|
| `client.ProductCatalogsAPI.ListAdCatalogFeedUploads(ctx)` | List a feed's uploads |
| `client.ProductCatalogsAPI.ListAdCatalogFeeds(ctx)` | List a catalog's product feeds |
| `client.ProductCatalogsAPI.ListAdCatalogProductSets(ctx)` | List a catalog's product sets |
| `client.ProductCatalogsAPI.ListAdCatalogProducts(ctx)` | List a catalog's products |
| `client.ProductCatalogsAPI.ListAdCatalogs(ctx)` | List Meta product catalogs |
| `client.ProductCatalogsAPI.CreateAdCatalog(ctx)` | Create a Meta product catalog |
| `client.ProductCatalogsAPI.CreateAdCatalogFeed(ctx)` | Create a product feed |
| `client.ProductCatalogsAPI.CreateAdCatalogFeedUpload(ctx)` | Fetch a feed file now |
| `client.ProductCatalogsAPI.CreateAdCatalogProduct(ctx)` | Add a product to a catalog |
| `client.ProductCatalogsAPI.CreateAdCatalogProductSet(ctx)` | Create a product set |
| `client.ProductCatalogsAPI.GetAdCatalog(ctx)` | Get a product catalog |
| `client.ProductCatalogsAPI.GetAdCatalogBatch(ctx)` | Get a bulk request's status |
| `client.ProductCatalogsAPI.GetAdCatalogProduct(ctx)` | Get a product |
| `client.ProductCatalogsAPI.UpdateAdCatalogProduct(ctx)` | Update a product |
| `client.ProductCatalogsAPI.UpdateAdCatalogProductSet(ctx)` | Update a product set |
| `client.ProductCatalogsAPI.DeleteAdCatalog(ctx)` | Delete a product catalog |
| `client.ProductCatalogsAPI.DeleteAdCatalogProduct(ctx)` | Delete a product |
| `client.ProductCatalogsAPI.DeleteAdCatalogProductSet(ctx)` | Delete a product set |
| `client.ProductCatalogsAPI.BatchAdCatalogProducts(ctx)` | Create, update or delete products in bulk |

### Products
| Method | Description |
|--------|-------------|
| `client.ProductsAPI.ListProducts(ctx)` | List products |
| `client.ProductsAPI.GetProduct(ctx)` | Get a product |
| `client.ProductsAPI.UpdateProduct(ctx)` | Update a product |

### RCS
| Method | Description |
|--------|-------------|
| `client.RCSAPI.ListRcsAgents(ctx)` | List RCS agents |
| `client.RCSAPI.ListRcsBrands(ctx)` | List RCS brands |
| `client.RCSAPI.ListRcsTestDevices(ctx)` | List RCS test phones |
| `client.RCSAPI.CreateRcsAgent(ctx)` | Request an RCS agent |
| `client.RCSAPI.GetRcsAgent(ctx)` | Get an RCS agent |
| `client.RCSAPI.GetRcsCapabilities(ctx)` | Check RCS capability |
| `client.RCSAPI.UpdateRcsAgent(ctx)` | Update an RCS agent |
| `client.RCSAPI.AddRcsTestDevice(ctx)` | Invite an RCS test phone |
| `client.RCSAPI.DeactivateRcsAgent(ctx)` | Deactivate an RCS agent |
| `client.RCSAPI.RemoveRcsTestDevice(ctx)` | Remove an RCS test phone |
| `client.RCSAPI.RequestRcsAgentLaunch(ctx)` | Send the launch filing |
| `client.RCSAPI.SendRcsMessage(ctx)` | Send an RCS message |
| `client.RCSAPI.UploadRcsAsset(ctx)` | Upload an RCS logo or banner |

### Reach and Frequency
| Method | Description |
|--------|-------------|
| `client.ReachAndFrequencyAPI.CreateRfPrediction(ctx)` | Create reach-frequency prediction |
| `client.ReachAndFrequencyAPI.GetRfPrediction(ctx)` | Get reach-frequency prediction |
| `client.ReachAndFrequencyAPI.CancelRfReservation(ctx)` | Cancel reach-frequency booking |
| `client.ReachAndFrequencyAPI.ReserveRfPrediction(ctx)` | Reserve reach-frequency inventory |

### Reviews (Inbox)
| Method | Description |
|--------|-------------|
| `client.ReviewsAPI.ListInboxReviews(ctx)` | List reviews |
| `client.ReviewsAPI.DeleteInboxReviewReply(ctx)` | Delete review reply |
| `client.ReviewsAPI.ReplyToInboxReview(ctx)` | Reply to review |

### SMS
| Method | Description |
|--------|-------------|
| `client.SMSAPI.ListSmsOptOuts(ctx)` | List SMS opt-outs |
| `client.SMSAPI.ListSmsRegistrations(ctx)` | List carrier registrations |
| `client.SMSAPI.ListSmsSenderIds(ctx)` | List alphanumeric sender IDs |
| `client.SMSAPI.CreateSmsOptOut(ctx)` | Record an SMS opt-out |
| `client.SMSAPI.CreateSmsSenderId(ctx)` | Create an alphanumeric sender ID |
| `client.SMSAPI.GetSmsRegistration(ctx)` | Get a carrier registration |
| `client.SMSAPI.DeleteSmsOptOut(ctx)` | Remove an SMS opt-out |
| `client.SMSAPI.DeleteSmsSenderId(ctx)` | Delete an alphanumeric sender ID |
| `client.SMSAPI.AppealSmsRegistration(ctx)` | Appeal a rejected campaign |
| `client.SMSAPI.DeactivateSmsRegistration(ctx)` | Deactivate a brand/campaign registration |
| `client.SMSAPI.DisableSmsOnNumber(ctx)` | Disable SMS on a number |
| `client.SMSAPI.EnableSmsOnNumber(ctx)` | Enable SMS on a number |
| `client.SMSAPI.LookupSmsNumber(ctx)` | Look up carrier + line type |
| `client.SMSAPI.PreflightSmsRegistration(ctx)` | Pre-check a carrier registration |
| `client.SMSAPI.RequestSmsSenderIdLimitIncrease(ctx)` | Request a higher sender ID daily limit |
| `client.SMSAPI.ResendSmsRegistrationOtp(ctx)` | Re-send the sole-prop OTP |
| `client.SMSAPI.RespondToSmsRegistrationReview(ctx)` | Reply to a change request |
| `client.SMSAPI.ReuseSmsRegistrationForNumber(ctx)` | Add number to SMS registration |
| `client.SMSAPI.SendSms(ctx)` | Send an SMS/MMS |
| `client.SMSAPI.ShareSmsRegistration(ctx)` | Create a registration share link |
| `client.SMSAPI.StartSmsRegistration(ctx)` | Start a carrier registration |
| `client.SMSAPI.UploadSmsOptInProof(ctx)` | Upload opt-in form proof for an appeal |
| `client.SMSAPI.UploadSmsOptInProofFile(ctx)` | Upload opt-in form proof |
| `client.SMSAPI.VerifySmsRegistrationOtp(ctx)` | Submit the sole-prop OTP |

### Sequences
| Method | Description |
|--------|-------------|
| `client.SequencesAPI.ListSequenceEnrollments(ctx)` | List enrollments for a sequence |
| `client.SequencesAPI.ListSequences(ctx)` | List sequences |
| `client.SequencesAPI.CreateSequence(ctx)` | Create sequence |
| `client.SequencesAPI.GetSequence(ctx)` | Get sequence with steps |
| `client.SequencesAPI.UpdateSequence(ctx)` | Update sequence |
| `client.SequencesAPI.DeleteSequence(ctx)` | Delete sequence |
| `client.SequencesAPI.ActivateSequence(ctx)` | Activate sequence |
| `client.SequencesAPI.EnrollContacts(ctx)` | Enroll contacts in a sequence |
| `client.SequencesAPI.PauseSequence(ctx)` | Pause sequence |
| `client.SequencesAPI.UnenrollContact(ctx)` | Unenroll contact |

### Slack
| Method | Description |
|--------|-------------|
| `client.SlackAPI.ListSlackMembers(ctx)` | List Slack workspace members |

### Support Assistant
| Method | Description |
|--------|-------------|
| `client.SupportAssistantAPI.ListSupportAnswers(ctx)` | List a thread's support answers |
| `client.SupportAssistantAPI.GetSupportAnswer(ctx)` | Get a support answer |
| `client.SupportAssistantAPI.AskSupportQuestion(ctx)` | Ask a support question |

### Tracking Tags
| Method | Description |
|--------|-------------|
| `client.TrackingTagsAPI.ListTrackingTagEvents(ctx)` | List conversion events |
| `client.TrackingTagsAPI.ListTrackingTagPartners(ctx)` | List partner businesses of a tag |
| `client.TrackingTagsAPI.ListTrackingTagSharedAccounts(ctx)` | List accounts it is shared with |
| `client.TrackingTagsAPI.ListTrackingTagUsers(ctx)` | List tag users |
| `client.TrackingTagsAPI.ListTrackingTags(ctx)` | List tracking tags |
| `client.TrackingTagsAPI.CreateTrackingTag(ctx)` | Create a tracking tag |
| `client.TrackingTagsAPI.CreateTrackingTagEvent(ctx)` | Create a conversion event |
| `client.TrackingTagsAPI.GetAdTrackingTags(ctx)` | Get ad tracking tags |
| `client.TrackingTagsAPI.GetTrackingTag(ctx)` | Get a tracking tag |
| `client.TrackingTagsAPI.GetTrackingTagDiagnostics(ctx)` | Get tag diagnostics |
| `client.TrackingTagsAPI.GetTrackingTagStats(ctx)` | Get aggregated event stats |
| `client.TrackingTagsAPI.GetTrackingTagStoreInstall(ctx)` | Get store install status |
| `client.TrackingTagsAPI.UpdateAdTrackingTags(ctx)` | Set ad tracking tags |
| `client.TrackingTagsAPI.UpdateTrackingTag(ctx)` | Update a tracking tag |
| `client.TrackingTagsAPI.UpdateTrackingTagEvent(ctx)` | Update a conversion event |
| `client.TrackingTagsAPI.DeleteTrackingTagEvent(ctx)` | Delete a conversion event |
| `client.TrackingTagsAPI.AddTrackingTagSharedAccount(ctx)` | Share with an ad account |
| `client.TrackingTagsAPI.AssignTrackingTagUser(ctx)` | Assign a user to a tag |
| `client.TrackingTagsAPI.InstallTrackingTagOnStore(ctx)` | Install on a Shopify, WordPress, Wix or Webflow site |
| `client.TrackingTagsAPI.RemoveTrackingTagFromStore(ctx)` | Remove from a Shopify, WordPress, Wix or Webflow site |
| `client.TrackingTagsAPI.RemoveTrackingTagSharedAccount(ctx)` | Stop sharing with an account |
| `client.TrackingTagsAPI.RemoveTrackingTagUser(ctx)` | Remove a user from a tag |

### Tracking links
| Method | Description |
|--------|-------------|
| `client.TrackingLinksAPI.ListTrackingLinks(ctx)` | List tracking links |
| `client.TrackingLinksAPI.CreateTrackingLink(ctx)` | Create a tracking link |
| `client.TrackingLinksAPI.GetTrackingLink(ctx)` | Get a tracking link |
| `client.TrackingLinksAPI.GetTrackingLinkStats(ctx)` | Get a tracking link's results |
| `client.TrackingLinksAPI.UpdateTrackingLink(ctx)` | Update a tracking link |
| `client.TrackingLinksAPI.DeleteTrackingLink(ctx)` | Delete a tracking link |
| `client.TrackingLinksAPI.RotateTrackingLinkPostbackToken(ctx)` | Rotate a tracking link's postback URL |

### Treasury
| Method | Description |
|--------|-------------|
| `client.TreasuryAPI.ListPayees(ctx)` | List payees |
| `client.TreasuryAPI.ListPaymentMethods(ctx)` | List saved cards |
| `client.TreasuryAPI.ListTopups(ctx)` | List top-ups |
| `client.TreasuryAPI.ListTransfers(ctx)` | List transfers |
| `client.TreasuryAPI.CreateHostedTopup(ctx)` | Add funds on a hosted payment page |
| `client.TreasuryAPI.CreatePayeeOnboardingLink(ctx)` | Create a payee onboarding link |
| `client.TreasuryAPI.CreatePaymentMethodSetupLink(ctx)` | Get a link to add a card |
| `client.TreasuryAPI.CreateTopup(ctx)` | Add funds |
| `client.TreasuryAPI.CreateTransfer(ctx)` | Create a transfer (removed) |
| `client.TreasuryAPI.GetAutoRecharge(ctx)` | Get auto top-up settings |
| `client.TreasuryAPI.GetBalance(ctx)` | Get balance |
| `client.TreasuryAPI.GetPaymentMethodSetupLink(ctx)` | Get where a card link stands |
| `client.TreasuryAPI.GetPayoutBatch(ctx)` | Get a payout batch |
| `client.TreasuryAPI.GetTopupInvoice(ctx)` | Get a top-up invoice |
| `client.TreasuryAPI.GetTopupReceipt(ctx)` | Get a top-up receipt |
| `client.TreasuryAPI.GetTopupStatement(ctx)` | Get a top-up invoice (alias) |
| `client.TreasuryAPI.GetTransfer(ctx)` | Get a transfer |
| `client.TreasuryAPI.UpdateAutoRecharge(ctx)` | Update auto top-up settings |
| `client.TreasuryAPI.CancelPayoutBatch(ctx)` | Cancel an unpaid payout batch |
| `client.TreasuryAPI.CancelTopup(ctx)` | Cancel a top-up |
| `client.TreasuryAPI.ConfirmPayoutBatch(ctx)` | Confirm a payout batch payment |
| `client.TreasuryAPI.ConfirmTopup(ctx)` | Confirm a top-up |
| `client.TreasuryAPI.PreviewTopup(ctx)` | Preview a top-up's tax |

### Twitter Engagement
| Method | Description |
|--------|-------------|
| `client.TwitterEngagementAPI.GetTweet(ctx)` | Look up a tweet |
| `client.TwitterEngagementAPI.BookmarkPost(ctx)` | Bookmark a tweet |
| `client.TwitterEngagementAPI.FollowUser(ctx)` | Follow a user |
| `client.TwitterEngagementAPI.RemoveBookmark(ctx)` | Remove bookmark |
| `client.TwitterEngagementAPI.RetweetPost(ctx)` | Retweet a post |
| `client.TwitterEngagementAPI.SearchTweets(ctx)` | Search recent tweets |
| `client.TwitterEngagementAPI.UndoRetweet(ctx)` | Undo retweet |
| `client.TwitterEngagementAPI.UnfollowUser(ctx)` | Unfollow a user |

### Validate
| Method | Description |
|--------|-------------|
| `client.ValidateAPI.ValidateMedia(ctx)` | Validate media URL |
| `client.ValidateAPI.ValidatePost(ctx)` | Validate post content |
| `client.ValidateAPI.ValidatePostLength(ctx)` | Validate character count |
| `client.ValidateAPI.ValidateSubreddit(ctx)` | Check subreddit existence |

### Verify
| Method | Description |
|--------|-------------|
| `client.VerifyAPI.CreateVerification(ctx)` | Send a verification code |
| `client.VerifyAPI.GetVerification(ctx)` | Get a verification |
| `client.VerifyAPI.CheckVerification(ctx)` | Check a verification code |

### Voice
| Method | Description |
|--------|-------------|
| `client.VoiceAPI.ListSipTrunks(ctx)` | List SIP trunks |
| `client.VoiceAPI.ListVoiceCalls(ctx)` | List phone calls |
| `client.VoiceAPI.CreateSipTrunk(ctx)` | Create a SIP trunk |
| `client.VoiceAPI.CreateVoiceCall(ctx)` | Place an outbound phone call |
| `client.VoiceAPI.CreateVoiceWebInboundSession(ctx)` | Register a browser to receive calls |
| `client.VoiceAPI.CreateVoiceWebSession(ctx)` | Mint a browser softphone session |
| `client.VoiceAPI.GetSipTrunk(ctx)` | Get a SIP trunk |
| `client.VoiceAPI.GetVoiceCall(ctx)` | Get a phone call |
| `client.VoiceAPI.GetVoiceCallEstimate(ctx)` | Estimate call cost |
| `client.VoiceAPI.GetVoiceCallRecording(ctx)` | Get a call recording |
| `client.VoiceAPI.DeleteSipTrunk(ctx)` | Delete a SIP trunk |
| `client.VoiceAPI.AttachNumberToSipTrunk(ctx)` | Attach a number to a SIP trunk |
| `client.VoiceAPI.DetachNumberFromSipTrunk(ctx)` | Detach a number from its SIP trunk |
| `client.VoiceAPI.DialVoiceWebCall(ctx)` | Dial from the browser softphone |
| `client.VoiceAPI.DisableVoiceOnNumber(ctx)` | Disable phone calling on a number |
| `client.VoiceAPI.EnableVoiceOnNumber(ctx)` | Enable phone calling on a number |
| `client.VoiceAPI.EndVoiceCall(ctx)` | Hang up a live call |
| `client.VoiceAPI.RotateSipTrunkCredentials(ctx)` | Rotate a SIP trunk's password |
| `client.VoiceAPI.TransferVoiceCall(ctx)` | Blind-transfer a live call |

### WhatsApp
| Method | Description |
|--------|-------------|
| `client.WhatsAppAPI.ListWhatsAppAccountEvents(ctx)` | List account notifications |
| `client.WhatsAppAPI.ListWhatsAppCatalogs(ctx)` | List the catalogs linked to a WhatsApp number |
| `client.WhatsAppAPI.ListWhatsAppConversions(ctx)` | List conversion events |
| `client.WhatsAppAPI.ListWhatsAppGroupChats(ctx)` | List active groups |
| `client.WhatsAppAPI.ListWhatsAppGroupJoinRequests(ctx)` | List join requests |
| `client.WhatsAppAPI.CreateWhatsAppDataset(ctx)` | Provision CTWA dataset |
| `client.WhatsAppAPI.CreateWhatsAppGroupChat(ctx)` | Create group |
| `client.WhatsAppAPI.CreateWhatsAppGroupInviteLink(ctx)` | Create invite link |
| `client.WhatsAppAPI.CreateWhatsAppTemplate(ctx)` | Create template |
| `client.WhatsAppAPI.GetWhatsAppBlockStatus(ctx)` | Check if a user is blocked |
| `client.WhatsAppAPI.GetWhatsAppBlockedUsers(ctx)` | List blocked users |
| `client.WhatsAppAPI.GetWhatsAppBusinessProfile(ctx)` | Get business profile |
| `client.WhatsAppAPI.GetWhatsAppCommerceSettings(ctx)` | Get a number's commerce settings |
| `client.WhatsAppAPI.GetWhatsAppConversationalAutomation(ctx)` | Get ice breakers and commands |
| `client.WhatsAppAPI.GetWhatsAppDataset(ctx)` | Get CTWA conversions dataset |
| `client.WhatsAppAPI.GetWhatsAppDisplayName(ctx)` | Get display name status |
| `client.WhatsAppAPI.GetWhatsAppGroupChat(ctx)` | Get group info |
| `client.WhatsAppAPI.GetWhatsAppMedia(ctx)` | Download WhatsApp media |
| `client.WhatsAppAPI.GetWhatsAppTemplate(ctx)` | Get template |
| `client.WhatsAppAPI.GetWhatsAppTemplateById(ctx)` | Get template by id |
| `client.WhatsAppAPI.GetWhatsAppTemplates(ctx)` | List templates |
| `client.WhatsAppAPI.GetWhatsappBusinessUsername(ctx)` | Get business username |
| `client.WhatsAppAPI.GetWhatsappBusinessUsernameSuggestions(ctx)` | Get username suggestions |
| `client.WhatsAppAPI.UpdateWhatsAppBusinessProfile(ctx)` | Update business profile |
| `client.WhatsAppAPI.UpdateWhatsAppCommerceSettings(ctx)` | Update a number's commerce settings |
| `client.WhatsAppAPI.UpdateWhatsAppDisplayName(ctx)` | Request display name change |
| `client.WhatsAppAPI.UpdateWhatsAppGroupChat(ctx)` | Update group settings |
| `client.WhatsAppAPI.UpdateWhatsAppTemplate(ctx)` | Update template |
| `client.WhatsAppAPI.UpdateWhatsAppTemplateById(ctx)` | Update template by id |
| `client.WhatsAppAPI.DeleteWhatsAppConversationalAutomation(ctx)` | Clear ice breakers and commands |
| `client.WhatsAppAPI.DeleteWhatsAppGroupChat(ctx)` | Delete group |
| `client.WhatsAppAPI.DeleteWhatsAppTemplate(ctx)` | Delete template |
| `client.WhatsAppAPI.DeleteWhatsAppTemplateById(ctx)` | Delete template by id |
| `client.WhatsAppAPI.DeleteWhatsappBusinessUsername(ctx)` | Delete business username |
| `client.WhatsAppAPI.AddWhatsAppGroupParticipants(ctx)` | Add participants |
| `client.WhatsAppAPI.ApproveWhatsAppGroupJoinRequests(ctx)` | Approve join requests |
| `client.WhatsAppAPI.BlockWhatsAppUsers(ctx)` | Block users |
| `client.WhatsAppAPI.LinkWhatsAppCatalog(ctx)` | Link a catalog to a WhatsApp number |
| `client.WhatsAppAPI.RegisterWhatsAppNumber(ctx)` | Register a connected WhatsApp number on the Cloud API |
| `client.WhatsAppAPI.RejectWhatsAppGroupJoinRequests(ctx)` | Reject join requests |
| `client.WhatsAppAPI.RemoveWhatsAppGroupParticipants(ctx)` | Remove participants |
| `client.WhatsAppAPI.RequestWhatsAppVerificationCode(ctx)` | Request a Meta re-verification code for a BYO WhatsApp number |
| `client.WhatsAppAPI.SendWhatsAppConversion(ctx)` | Send WhatsApp conversion event |
| `client.WhatsAppAPI.SetWhatsAppConversationalAutomation(ctx)` | Set ice breakers and commands |
| `client.WhatsAppAPI.SetWhatsappBusinessUsername(ctx)` | Set business username |
| `client.WhatsAppAPI.UnblockWhatsAppUsers(ctx)` | Unblock users |
| `client.WhatsAppAPI.UnlinkWhatsAppCatalog(ctx)` | Unlink a catalog from a WhatsApp number |
| `client.WhatsAppAPI.UploadWhatsAppProfilePhoto(ctx)` | Upload profile picture |
| `client.WhatsAppAPI.VerifyWhatsAppNumber(ctx)` | Verify the Meta re-verification code for a BYO WhatsApp number |

### WhatsApp Calling
| Method | Description |
|--------|-------------|
| `client.WhatsAppCallingAPI.ListWhatsAppCalls(ctx)` | List call history for an account |
| `client.WhatsAppCallingAPI.GetWhatsAppCall(ctx)` | Get a single call |
| `client.WhatsAppCallingAPI.GetWhatsAppCallEstimate(ctx)` | Estimate per-minute cost |
| `client.WhatsAppCallingAPI.GetWhatsAppCallPermissions(ctx)` | Check call permission |
| `client.WhatsAppCallingAPI.GetWhatsAppCallRecording(ctx)` | Get a call recording |
| `client.WhatsAppCallingAPI.GetWhatsAppCalling(ctx)` | Get calling config for a number |
| `client.WhatsAppCallingAPI.GetWhatsAppCallingConfig(ctx)` | Get calling config for an account |
| `client.WhatsAppCallingAPI.UpdateWhatsAppCalling(ctx)` | Update calling config |
| `client.WhatsAppCallingAPI.UpdateWhatsAppCallingLegacy(ctx)` | Update calling config |
| `client.WhatsAppCallingAPI.DisableWhatsAppCalling(ctx)` | Disable calling on a number |
| `client.WhatsAppCallingAPI.DisableWhatsAppCallingLegacy(ctx)` | Disable calling on a number |
| `client.WhatsAppCallingAPI.EnableWhatsAppCalling(ctx)` | Enable calling on a number |
| `client.WhatsAppCallingAPI.EnableWhatsAppCallingLegacy(ctx)` | Enable calling on a number |
| `client.WhatsAppCallingAPI.InitiateWhatsAppCall(ctx)` | Initiate outbound call |
| `client.WhatsAppCallingAPI.StartWhatsAppCallerIdVerification(ctx)` | Start caller-ID verification for a customer-brought number |
| `client.WhatsAppCallingAPI.VerifyWhatsAppCallerId(ctx)` | Confirm the caller-ID verification code |

### WhatsApp Flows
| Method | Description |
|--------|-------------|
| `client.WhatsAppFlowsAPI.ListWhatsAppFlowResponses(ctx)` | List flow responses |
| `client.WhatsAppFlowsAPI.ListWhatsAppFlowVersions(ctx)` | List flow versions |
| `client.WhatsAppFlowsAPI.ListWhatsAppFlows(ctx)` | List flows |
| `client.WhatsAppFlowsAPI.CreateWhatsAppFlow(ctx)` | Create flow |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlow(ctx)` | Get flow |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlowJson(ctx)` | Get flow JSON asset |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlowPreview(ctx)` | Get flow preview URL |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlowsEncryptionKey(ctx)` | Get Flows encryption key status |
| `client.WhatsAppFlowsAPI.UpdateWhatsAppFlow(ctx)` | Update flow |
| `client.WhatsAppFlowsAPI.DeleteWhatsAppFlow(ctx)` | Delete flow |
| `client.WhatsAppFlowsAPI.DeprecateWhatsAppFlow(ctx)` | Deprecate flow |
| `client.WhatsAppFlowsAPI.PublishWhatsAppFlow(ctx)` | Publish flow |
| `client.WhatsAppFlowsAPI.SendWhatsAppFlowMessage(ctx)` | Send flow message |
| `client.WhatsAppFlowsAPI.SetWhatsAppFlowsEncryptionKey(ctx)` | Register a Flows encryption key |
| `client.WhatsAppFlowsAPI.UploadWhatsAppFlowJson(ctx)` | Upload flow JSON |

### WhatsApp Phone Numbers
| Method | Description |
|--------|-------------|
| `client.WhatsAppPhoneNumbersAPI.ListWhatsAppNumberCountries(ctx)` | List offerable number countries |
| `client.WhatsAppPhoneNumbersAPI.CreateWhatsAppNumberKycLink(ctx)` | Create a hosted KYC link |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppNumberInfo(ctx)` | Get number status |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppNumberKycForm(ctx)` | Get KYC form spec |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppNumberRemediation(ctx)` | Get declined requirements |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppPhoneNumber(ctx)` | Get phone number |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppPhoneNumbers(ctx)` | List phone numbers |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppPricingAnalytics(ctx)` | Get pricing analytics |
| `client.WhatsAppPhoneNumbersAPI.CheckWhatsAppNumberAvailability(ctx)` | Check country availability |
| `client.WhatsAppPhoneNumbersAPI.MoveWhatsAppNumberToProfile(ctx)` | Move a number to another profile |
| `client.WhatsAppPhoneNumbersAPI.PurchaseWhatsAppPhoneNumber(ctx)` | Purchase phone number |
| `client.WhatsAppPhoneNumbersAPI.ReleaseWhatsAppPhoneNumber(ctx)` | Release phone number |
| `client.WhatsAppPhoneNumbersAPI.RemediateWhatsAppNumber(ctx)` | Resubmit a declined number |
| `client.WhatsAppPhoneNumbersAPI.SearchAvailableWhatsAppNumbers(ctx)` | Search available numbers |
| `client.WhatsAppPhoneNumbersAPI.SubmitWhatsAppNumberKyc(ctx)` | Submit KYC |
| `client.WhatsAppPhoneNumbersAPI.UploadWhatsAppNumberKycDocument(ctx)` | Upload a KYC document |
| `client.WhatsAppPhoneNumbersAPI.ValidateWhatsAppNumberKycAddress(ctx)` | Pre-validate KYC address |

### WhatsApp Sandbox
| Method | Description |
|--------|-------------|
| `client.WhatsAppSandboxAPI.ListWhatsAppSandboxSessions(ctx)` | List your sandbox sessions |
| `client.WhatsAppSandboxAPI.CreateWhatsAppSandboxSession(ctx)` | Start a sandbox activation |
| `client.WhatsAppSandboxAPI.DeleteWhatsAppSandboxSession(ctx)` | Revoke a sandbox session |

### WhatsApp Templates
| Method | Description |
|--------|-------------|
| `client.WhatsAppTemplatesAPI.GetWhatsAppLibraryTemplate(ctx)` | Look up a library template |

### Workflows
| Method | Description |
|--------|-------------|
| `client.WorkflowsAPI.ListWorkflowExecutionEvents(ctx)` | Get an execution's timeline |
| `client.WorkflowsAPI.ListWorkflowExecutions(ctx)` | List workflow runs |
| `client.WorkflowsAPI.ListWorkflowVersions(ctx)` | List a workflow's version history |
| `client.WorkflowsAPI.ListWorkflows(ctx)` | List workflows |
| `client.WorkflowsAPI.CreateWorkflow(ctx)` | Create workflow |
| `client.WorkflowsAPI.GetWorkflow(ctx)` | Get workflow with graph |
| `client.WorkflowsAPI.GetWorkflowVersion(ctx)` | Get a specific workflow version |
| `client.WorkflowsAPI.UpdateWorkflow(ctx)` | Update workflow |
| `client.WorkflowsAPI.DeleteWorkflow(ctx)` | Delete workflow |
| `client.WorkflowsAPI.ActivateWorkflow(ctx)` | Activate workflow |
| `client.WorkflowsAPI.DuplicateWorkflow(ctx)` | Duplicate a workflow |
| `client.WorkflowsAPI.PauseWorkflow(ctx)` | Pause workflow |
| `client.WorkflowsAPI.RestoreWorkflowVersion(ctx)` | Restore a workflow version |
| `client.WorkflowsAPI.TakeOverWorkflow(ctx)` | Take over a workflow |
| `client.WorkflowsAPI.TriggerApiCallWorkflow(ctx)` | Start an API-triggered workflow |
| `client.WorkflowsAPI.TriggerWorkflow(ctx)` | Manually start a workflow run |

### Workspaces
| Method | Description |
|--------|-------------|
| `client.WorkspacesAPI.ListWorkspaces(ctx)` | List workspaces |
| `client.WorkspacesAPI.CreateWorkspace(ctx)` | Create workspace |
| `client.WorkspacesAPI.CreateWorkspaceApiKey(ctx)` | Create workspace key |
| `client.WorkspacesAPI.GetWorkspace(ctx)` | Get workspace |
| `client.WorkspacesAPI.UpdateWorkspace(ctx)` | Rename workspace |
| `client.WorkspacesAPI.DeleteWorkspace(ctx)` | Delete workspace |

### iMessage
| Method | Description |
|--------|-------------|
| `client.IMessageAPI.ListImessageAudience(ctx)` | List iMessage audience |
| `client.IMessageAPI.ListImessageAvailableNumbers(ctx)` | List instantly available iMessage numbers |
| `client.IMessageAPI.ListImessageSandboxContacts(ctx)` | List iMessage sandbox contacts |
| `client.IMessageAPI.ListImessageSenderOrders(ctx)` | List iMessage sender orders |
| `client.IMessageAPI.ListImessageSenders(ctx)` | List iMessage senders |
| `client.IMessageAPI.CreateImessageGroup(ctx)` | Start an iMessage group chat |
| `client.IMessageAPI.CreateImessageOptInLink(ctx)` | Create a tracked iMessage opt-in link |
| `client.IMessageAPI.GetImessageGroup(ctx)` | Get an iMessage group |
| `client.IMessageAPI.GetImessageSender(ctx)` | Get iMessage sender status |
| `client.IMessageAPI.UpdateImessageGroup(ctx)` | Rename an iMessage group or change its photo |
| `client.IMessageAPI.UpdateImessageSender(ctx)` | Update an iMessage sender |
| `client.IMessageAPI.AddImessageGroupParticipant(ctx)` | Add a participant to an iMessage group |
| `client.IMessageAPI.AddImessageSandboxContact(ctx)` | Add an iMessage sandbox contact |
| `client.IMessageAPI.CancelImessageSender(ctx)` | Cancel an iMessage sender |
| `client.IMessageAPI.OrderImessageSender(ctx)` | Order a new iMessage sender |
| `client.IMessageAPI.RegisterImessageSender(ctx)` | Register an iMessage sender |
| `client.IMessageAPI.RemoveImessageGroupParticipant(ctx)` | Remove a participant from an iMessage group |
| `client.IMessageAPI.RemoveImessageSandboxContact(ctx)` | Remove an iMessage sandbox contact |
| `client.IMessageAPI.ReserveImessageAvailableNumber(ctx)` | Reserve an available iMessage number |
| `client.IMessageAPI.SetImessageSubscription(ctx)` | Subscribe or opt out an iMessage contact |

### Invites
| Method | Description |
|--------|-------------|
| `client.InvitesAPI.CreateInviteToken(ctx)` | Create invite token |

## SDK Reference

### Posts
| Method | Description |
|--------|-------------|
| `client.PostsAPI.ListPosts(ctx)` | List posts |
| `client.PostsAPI.BulkDeletePosts(ctx)` | Delete posts in bulk |
| `client.PostsAPI.BulkUploadPosts(ctx)` | Bulk upload from CSV |
| `client.PostsAPI.CreatePost(ctx)` | Create post |
| `client.PostsAPI.GetPost(ctx)` | Get post |
| `client.PostsAPI.UpdatePost(ctx)` | Update post |
| `client.PostsAPI.UpdatePostMetadata(ctx)` | Update post metadata |
| `client.PostsAPI.DeletePost(ctx)` | Delete post |
| `client.PostsAPI.EditPost(ctx)` | Edit published post |
| `client.PostsAPI.HidePost(ctx)` | Hide post |
| `client.PostsAPI.PinPost(ctx)` | Pin post |
| `client.PostsAPI.RetryPost(ctx)` | Retry failed post |
| `client.PostsAPI.ReviewPost(ctx)` | Approve or reject a post |
| `client.PostsAPI.SetPostCommentsEnabled(ctx)` | Turn comments on or off |
| `client.PostsAPI.UnpinPost(ctx)` | Unpin post |
| `client.PostsAPI.UnpublishPost(ctx)` | Unpublish post |

### Accounts
| Method | Description |
|--------|-------------|
| `client.AccountsAPI.GetAllAccountsHealth(ctx)` | Check accounts health |
| `client.AccountsAPI.ListAccounts(ctx)` | List accounts |
| `client.AccountsAPI.ListBusinessPartners(ctx)` | List partner businesses of the Page |
| `client.AccountsAPI.ListGohighlevelAudienceSyncs(ctx)` | List LeadConnector tag audience syncs |
| `client.AccountsAPI.ListHubSpotContactProperties(ctx)` | List HubSpot contact properties |
| `client.AccountsAPI.ListTikTokCommercialMusic(ctx)` | List trending commercial music |
| `client.AccountsAPI.GetAccount(ctx)` | Get account |
| `client.AccountsAPI.GetAccountHealth(ctx)` | Check account health |
| `client.AccountsAPI.GetAccountPosts(ctx)` | List posts published on the platform |
| `client.AccountsAPI.GetBlueskySettings(ctx)` | Get Bluesky account settings |
| `client.AccountsAPI.GetChargebeeSettings(ctx)` | Get Chargebee sales settings |
| `client.AccountsAPI.GetFollowerStats(ctx)` | Get follower stats |
| `client.AccountsAPI.GetGohighlevelFunnelTracking(ctx)` | Get LeadConnector funnel tracking |
| `client.AccountsAPI.GetGohighlevelSettings(ctx)` | Get LeadConnector account settings |
| `client.GMBReviewsAPI.GetGoogleBusinessReview(ctx)` | Get a review |
| `client.GMBReviewsAPI.GetGoogleBusinessReviews(ctx)` | Get reviews |
| `client.AccountsAPI.GetHubSpotSettings(ctx)` | Get HubSpot account settings |
| `client.AccountsAPI.GetInstagramFollowStatus(ctx)` | Check whether an Instagram user follows the account |
| `client.LinkedInMentionsAPI.GetLinkedInMentions(ctx)` | Resolve LinkedIn mention |
| `client.AccountsAPI.GetPaddleSettings(ctx)` | Get Paddle sales settings |
| `client.AccountsAPI.GetSalesforceSettings(ctx)` | Get Salesforce account settings |
| `client.AccountsAPI.GetSlackSettings(ctx)` | Get Slack account settings |
| `client.AccountsAPI.GetStoreSettings(ctx)` | Get Shopify or WooCommerce store settings |
| `client.AccountsAPI.GetStripeSettings(ctx)` | Get Stripe account settings |
| `client.AccountsAPI.GetTikTokCreatorInfo(ctx)` | Get TikTok creator info |
| `client.AccountsAPI.GetWhopSettings(ctx)` | Get Whop sales settings |
| `client.AccountsAPI.UpdateAccount(ctx)` | Update account |
| `client.AccountsAPI.UpdateBlueskySettings(ctx)` | Update Bluesky account settings |
| `client.AccountsAPI.UpdateChargebeeSettings(ctx)` | Update Chargebee sales settings |
| `client.AccountsAPI.UpdateGohighlevelSettings(ctx)` | Update LeadConnector account settings |
| `client.AccountsAPI.UpdateHubSpotSettings(ctx)` | Update HubSpot account settings |
| `client.AccountsAPI.UpdatePaddleSettings(ctx)` | Update Paddle sales settings |
| `client.AccountsAPI.UpdateSalesforceSettings(ctx)` | Update Salesforce account settings |
| `client.AccountsAPI.UpdateSlackSettings(ctx)` | Update Slack account settings |
| `client.AccountsAPI.UpdateStoreSettings(ctx)` | Update Shopify or WooCommerce store settings |
| `client.AccountsAPI.UpdateStripeSettings(ctx)` | Update Stripe account settings |
| `client.AccountsAPI.UpdateWhopSettings(ctx)` | Update Whop sales settings |
| `client.AccountsAPI.DeleteAccount(ctx)` | Disconnect account |
| `client.GMBReviewsAPI.DeleteGoogleBusinessReviewReply(ctx)` | Delete a review reply |
| `client.GMBReviewsAPI.BatchGetGoogleBusinessReviews(ctx)` | Batch get reviews |
| `client.AccountsAPI.GrantBusinessPartner(ctx)` | Share the Page with a partner business |
| `client.AccountsAPI.MoveAccountToProfile(ctx)` | Move account to another profile |
| `client.GMBReviewsAPI.ReplyToGoogleBusinessReview(ctx)` | Reply to a review |
| `client.AccountsAPI.RevokeBusinessPartner(ctx)` | Revoke a partner business from the Page |
| `client.AccountsAPI.SearchTikTokLocations(ctx)` | Search TikTok location tags |
| `client.AccountsAPI.SendGohighlevelPastWonDeals(ctx)` | Send past LeadConnector won deals as conversions |
| `client.AccountsAPI.StartGohighlevelAudienceSync(ctx)` | Sync a LeadConnector tag to ad audiences |
| `client.AccountsAPI.StopGohighlevelAudienceSync(ctx)` | Stop a LeadConnector tag audience sync |
| `client.AccountsAPI.VerifyGohighlevelFunnelTracking(ctx)` | Check the Zernio tag on a LeadConnector funnel page |

### Profiles
| Method | Description |
|--------|-------------|
| `client.ProfilesAPI.ListProfiles(ctx)` | List profiles |
| `client.ProfilesAPI.CreateProfile(ctx)` | Create profile |
| `client.ProfilesAPI.GetProfile(ctx)` | Get profile |
| `client.ProfilesAPI.GetProfileLimits(ctx)` | Get profile call limits |
| `client.ProfilesAPI.UpdateProfile(ctx)` | Update profile |
| `client.ProfilesAPI.DeleteProfile(ctx)` | Delete profile |

### Analytics
| Method | Description |
|--------|-------------|
| `client.AnalyticsAPI.ListExternalPosts(ctx)` | List an account's synced posts |
| `client.AnalyticsAPI.ListFacebookTaggedPosts(ctx)` | List the posts a Facebook Page is tagged in |
| `client.AnalyticsAPI.ListFacebookVisitorPosts(ctx)` | List visitor posts on a Facebook Page |
| `client.AnalyticsAPI.ListGoogleSearchConsoleSitemaps(ctx)` | List Google Search Console sitemaps |
| `client.AnalyticsAPI.ListPostAuthenticity(ctx)` | List authenticity scores |
| `client.AnalyticsAPI.ListTrackingWindows(ctx)` | List tracking windows |
| `client.AnalyticsAPI.GetAnalytics(ctx)` | Get post analytics |
| `client.AnalyticsAPI.GetAnalyticsDashboard(ctx)` | Get an analytics dashboard |
| `client.AnalyticsAPI.GetAnalyticsDelta(ctx)` | Analytics changed since a cursor |
| `client.AnalyticsAPI.GetAnalyticsShareCard(ctx)` | Get a period's shareable stats |
| `client.AnalyticsAPI.GetAnalyticsShareCardImage(ctx)` | Get a period's share card image |
| `client.AnalyticsAPI.GetBestTimeToPost(ctx)` | Get best times to post |
| `client.AnalyticsAPI.GetCampaignManagerFloodlightReport(ctx)` | Get a Campaign Manager 360 Floodlight report |
| `client.AnalyticsAPI.GetCampaignManagerStandardReport(ctx)` | Get a Campaign Manager 360 standard report |
| `client.AnalyticsAPI.GetContentDecay(ctx)` | Get content performance decay |
| `client.AnalyticsAPI.GetContentFormatBreakdown(ctx)` | Get performance by content format |
| `client.AnalyticsAPI.GetDailyMetrics(ctx)` | Get daily aggregated metrics |
| `client.AnalyticsAPI.GetFacebookDemographics(ctx)` | Get Facebook Page demographics |
| `client.AnalyticsAPI.GetFacebookPageInsights(ctx)` | Get Facebook Page insights |
| `client.AnalyticsAPI.GetFacebookPostEarnings(ctx)` | Get Facebook post monetization earnings |
| `client.AnalyticsAPI.GetFacebookPostReactions(ctx)` | Get Facebook post reactions |
| `client.AnalyticsAPI.GetGoogleAnalyticsMetadata(ctx)` | List Google Analytics (GA4) dimensions and metrics |
| `client.AnalyticsAPI.GetGoogleBusinessPerformance(ctx)` | Get Google Business Profile performance metrics |
| `client.AnalyticsAPI.GetGoogleBusinessSearchKeywords(ctx)` | Get Google Business Profile search keywords |
| `client.AnalyticsAPI.GetInstagramAccountInsights(ctx)` | Get Instagram insights |
| `client.AnalyticsAPI.GetInstagramDemographics(ctx)` | Get Instagram demographics |
| `client.AnalyticsAPI.GetInstagramFollowerHistory(ctx)` | Get Instagram follower history |
| `client.AnalyticsAPI.GetInstagramOnlineFollowers(ctx)` | Get Instagram online followers |
| `client.AnalyticsAPI.GetLinkedInAggregateAnalytics(ctx)` | Get LinkedIn aggregate stats |
| `client.AnalyticsAPI.GetLinkedInDemographics(ctx)` | Get LinkedIn organization follower demographics |
| `client.AnalyticsAPI.GetLinkedInOrgAggregateAnalytics(ctx)` | Get LinkedIn org analytics |
| `client.AnalyticsAPI.GetLinkedInPostAnalytics(ctx)` | Get LinkedIn post stats |
| `client.AnalyticsAPI.GetLinkedInPostReactions(ctx)` | Get LinkedIn post reactions |
| `client.AnalyticsAPI.GetPinterestAccountInsights(ctx)` | Get Pinterest account-level insights |
| `client.AnalyticsAPI.GetPostAuthenticity(ctx)` | Get a post's authenticity score |
| `client.AnalyticsAPI.GetPostSamples(ctx)` | Get post samples |
| `client.AnalyticsAPI.GetPostTimeline(ctx)` | Get post analytics timeline |
| `client.AnalyticsAPI.GetPostingFrequency(ctx)` | Get frequency vs engagement |
| `client.AnalyticsAPI.GetTikTokAccountInsights(ctx)` | Get TikTok account-level insights |
| `client.AnalyticsAPI.GetTikTokDemographics(ctx)` | Get TikTok follower demographics |
| `client.AnalyticsAPI.GetTrackingWindow(ctx)` | Get a tracking window |
| `client.AnalyticsAPI.GetYouTubeChannelInsights(ctx)` | Get YouTube channel insights |
| `client.AnalyticsAPI.GetYouTubeDailyViews(ctx)` | Get YouTube daily views |
| `client.AnalyticsAPI.GetYouTubeDemographics(ctx)` | Get YouTube demographics |
| `client.AnalyticsAPI.GetYouTubeVideoRetention(ctx)` | Get YouTube video retention curve |
| `client.AnalyticsAPI.CancelTrackingWindow(ctx)` | Cancel a tracking window |
| `client.AnalyticsAPI.InspectGoogleSearchConsoleUrl(ctx)` | Inspect a URL in Google Search Console |
| `client.AnalyticsAPI.OpenTrackingWindow(ctx)` | Open a tracking window |
| `client.AnalyticsAPI.QueryGoogleSearchConsoleSearchAnalytics(ctx)` | Query Google Search Console search analytics |
| `client.AnalyticsAPI.RunGoogleAnalyticsRealtimeReport(ctx)` | Run a Google Analytics (GA4) realtime report |
| `client.AnalyticsAPI.RunGoogleAnalyticsReport(ctx)` | Run a Google Analytics (GA4) report |
| `client.AnalyticsAPI.SyncExternalPosts(ctx)` | Sync an external post |

### Account Groups
| Method | Description |
|--------|-------------|
| `client.AccountGroupsAPI.ListAccountGroups(ctx)` | List groups |
| `client.AccountGroupsAPI.CreateAccountGroup(ctx)` | Create group |
| `client.AccountGroupsAPI.UpdateAccountGroup(ctx)` | Update group |
| `client.AccountGroupsAPI.DeleteAccountGroup(ctx)` | Delete group |

### Queue
| Method | Description |
|--------|-------------|
| `client.QueueAPI.ListQueueSlots(ctx)` | List schedules |
| `client.QueueAPI.CreateQueueSlot(ctx)` | Create schedule |
| `client.QueueAPI.GetNextQueueSlot(ctx)` | Get next available slot |
| `client.QueueAPI.UpdateQueueSlot(ctx)` | Update schedule |
| `client.QueueAPI.DeleteQueueSlot(ctx)` | Delete schedule |
| `client.QueueAPI.PreviewQueue(ctx)` | Preview upcoming slots |

### Webhooks
| Method | Description |
|--------|-------------|
| `client.WebhooksAPI.CreateWebhookSettings(ctx)` | Create webhook |
| `client.WebhooksAPI.GetWebhookDeliveryStats(ctx)` | Get delivery stats per webhook |
| `client.WebhooksAPI.GetWebhookLogFacets(ctx)` | Count webhook deliveries by status and event |
| `client.WebhooksAPI.GetWebhookLogHistogram(ctx)` | Count webhook deliveries over time |
| `client.WebhooksAPI.GetWebhookLogs(ctx)` | List webhook delivery logs |
| `client.WebhooksAPI.GetWebhookSettings(ctx)` | List webhooks |
| `client.WebhooksAPI.UpdateWebhookSettings(ctx)` | Update webhook |
| `client.WebhooksAPI.DeleteWebhookSettings(ctx)` | Delete webhook |
| `client.WebhooksAPI.RedeliverWebhookEvent(ctx)` | Redeliver a webhook event |
| `client.WebhooksAPI.TestWebhook(ctx)` | Send test webhook |

### API Keys
| Method | Description |
|--------|-------------|
| `client.APIKeysAPI.ListApiKeys(ctx)` | List keys |
| `client.APIKeysAPI.CreateApiKey(ctx)` | Create key |
| `client.APIKeysAPI.DeleteApiKey(ctx)` | Delete key |
| `client.APIKeysAPI.VerifyCredential(ctx)` | Verify credential |

### Media
| Method | Description |
|--------|-------------|
| `client.MediaAPI.GetMediaPresignedUrl(ctx)` | Get upload URL |
| `client.MediaAPI.PrepareMedia(ctx)` | Prepare media for a platform |

### Users
| Method | Description |
|--------|-------------|
| `client.UsersAPI.ListUsers(ctx)` | List users |
| `client.UsersAPI.GetCurrentUser(ctx)` | Get the current user |
| `client.UsersAPI.GetUser(ctx)` | Get user |
| `client.UsersAPI.RemoveUser(ctx)` | Remove member |

### Usage
| Method | Description |
|--------|-------------|
| `client.UsageAPI.GetAdsAddonAccess(ctx)` | Check ads access |
| `client.UsageAPI.GetAnalyticsAddonAccess(ctx)` | Check Analytics add-on access |
| `client.UsageAPI.GetBilling(ctx)` | Account billing snapshot (plan, cycle, balance, caps, status) |
| `client.UsageAPI.GetBillingDetails(ctx)` | Get billing details |
| `client.UsageAPI.GetCallsUsage(ctx)` | Calling usage and cost |
| `client.UsageAPI.GetInboxAddonAccess(ctx)` | Check Inbox add-on access |
| `client.UsageAPI.GetSmsUsage(ctx)` | SMS usage (volumes) |
| `client.UsageAPI.GetUsage(ctx)` | Usage snapshot (default) or billed-spend metering (with params) |
| `client.UsageAPI.GetUsageStats(ctx)` | Get plan and usage snapshot (plan, limits, payment status) |
| `client.UsageAPI.GetXApiPricing(ctx)` | Get X API pricing table |
| `client.UsageAPI.UpdateAutoUpgrade(ctx)` | Turn plan auto-upgrade on or off |
| `client.UsageAPI.UpdateBillingDetails(ctx)` | Update billing details |

### Logs
| Method | Description |
|--------|-------------|
| `client.LogsAPI.ListLogs(ctx)` | List activity logs |
| `client.LogsAPI.GetLogFacets(ctx)` | Count activity logs by field value |
| `client.LogsAPI.GetLogHistogram(ctx)` | Count activity logs over time |
| `client.LogsAPI.ExportLogs(ctx)` | Export activity logs |

### Connect (OAuth)
| Method | Description |
|--------|-------------|
| `client.ConnectAPI.ListCampaignManagerProfiles(ctx)` | List Campaign Manager 360 profiles for a pending connect |
| `client.ConnectAPI.ListConnectCustomDomains(ctx)` | List the workspace's custom domains |
| `client.ConnectAPI.ListFacebookPages(ctx)` | List Facebook pages |
| `client.ConnectAPI.ListGoogleAnalyticsProperties(ctx)` | List Google Analytics properties for a pending connect |
| `client.ConnectAPI.ListGoogleBusinessCategories(ctx)` | List Google Business Profile categories |
| `client.ConnectAPI.ListGoogleBusinessLocations(ctx)` | List Google Business Profile locations |
| `client.ConnectAPI.ListGoogleSearchConsoleSites(ctx)` | List Search Console sites for a pending connect |
| `client.ConnectAPI.ListInstagramPages(ctx)` | List Pages with a linked Instagram account |
| `client.ConnectAPI.ListLinkedInOrganizations(ctx)` | List LinkedIn orgs |
| `client.ConnectAPI.ListOAuthApps(ctx)` | List your OAuth apps |
| `client.ConnectAPI.ListOrgConnectionUsers(ctx)` | List an organization's users |
| `client.ConnectAPI.ListOrgConnections(ctx)` | List organization connections |
| `client.ConnectAPI.ListPinterestBoardsForSelection(ctx)` | List Pinterest boards |
| `client.ConnectAPI.ListSlackChannels(ctx)` | List Slack channels for the channel picker |
| `client.ConnectAPI.ListSnapchatProfiles(ctx)` | List Snapchat profiles |
| `client.ConnectAPI.ListWhatsAppPhoneNumbers(ctx)` | List numbers for selection |
| `client.ConnectAPI.CreateConnectCustomDomain(ctx)` | Add a custom domain |
| `client.ConnectAPI.CreateGoogleBusinessLocation(ctx)` | Create Google Business Profile location |
| `client.ConnectAPI.CreateGoogleOrgConnection(ctx)` | Start a Google Workspace organization connection |
| `client.ConnectAPI.CreateMicrosoftOrgConnection(ctx)` | Start a Microsoft 365 organization connection |
| `client.ConnectAPI.CreateOAuthApp(ctx)` | Add an OAuth app |
| `client.ConnectAPI.CreatePinterestBoard(ctx)` | Create Pinterest board |
| `client.ConnectAPI.CreatePlatformInvite(ctx)` | Create a connect link |
| `client.ConnectAPI.CreateYoutubePlaylist(ctx)` | Create YouTube playlist |
| `client.ConnectAPI.GetAmazonAdsConnectUrl(ctx)` | Get Amazon Ads OAuth connect URL |
| `client.ConnectAPI.GetCampaignManagerConnectUrl(ctx)` | Get Campaign Manager 360 OAuth connect URL |
| `client.ConnectAPI.GetConnectCustomDomain(ctx)` | Get a custom domain |
| `client.ConnectAPI.GetConnectHandoff(ctx)` | Get a phone handoff |
| `client.ConnectAPI.GetConnectUrl(ctx)` | Get OAuth connect URL |
| `client.ConnectAPI.GetConnectWelcomeScreen(ctx)` | Get the saved welcome screen |
| `client.ConnectAPI.GetEmailConnectUrl(ctx)` | Get a hosted link to connect any mailbox |
| `client.ConnectAPI.GetFacebookPages(ctx)` | List Facebook pages |
| `client.ConnectAPI.GetGmbLocations(ctx)` | List Google Business Profile locations |
| `client.ConnectAPI.GetGohighlevelConnectUrl(ctx)` | Get LeadConnector OAuth connect URL |
| `client.ConnectAPI.GetGoogleAnalyticsConnectUrl(ctx)` | Get Google Analytics OAuth connect URL |
| `client.ConnectAPI.GetGoogleSearchConsoleConnectUrl(ctx)` | Get Google Search Console OAuth connect URL |
| `client.ConnectAPI.GetHubSpotConnectUrl(ctx)` | Get HubSpot OAuth connect URL |
| `client.ConnectAPI.GetLinkedInOrganizations(ctx)` | List LinkedIn orgs |
| `client.ConnectAPI.GetOAuthApp(ctx)` | Get an OAuth app |
| `client.ConnectAPI.GetOrgConnection(ctx)` | Get an organization connection |
| `client.ConnectAPI.GetPageWebhookSubscription(ctx)` | Read an account's webhook subscription |
| `client.ConnectAPI.GetPendingOAuthData(ctx)` | Get pending OAuth data |
| `client.ConnectAPI.GetPinterestBoards(ctx)` | List Pinterest boards |
| `client.ConnectAPI.GetRedditFlairs(ctx)` | List subreddit flairs |
| `client.ConnectAPI.GetRedditSubreddits(ctx)` | List Reddit subreddits |
| `client.ConnectAPI.GetSalesforceConnectUrl(ctx)` | Get Salesforce OAuth connect URL |
| `client.ConnectAPI.GetShopifyConnectUrl(ctx)` | Get Shopify OAuth connect URL |
| `client.ConnectAPI.GetStripeConnectUrl(ctx)` | Get Stripe connect URL |
| `client.ConnectAPI.GetSubredditRules(ctx)` | Get subreddit rules |
| `client.ConnectAPI.GetTelegramConnectStatus(ctx)` | Generate Telegram code |
| `client.ConnectAPI.GetWebflowConnectUrl(ctx)` | Get Webflow OAuth URL |
| `client.ConnectAPI.GetWechatConnectUrl(ctx)` | Get WeChat QR authorization URL |
| `client.ConnectAPI.GetWechatIpWhitelist(ctx)` | Get WeChat IP whitelist |
| `client.ConnectAPI.GetWhatsAppSdkConfig(ctx)` | Get Embedded Signup SDK config |
| `client.ConnectAPI.GetWixConnectUrl(ctx)` | Get Wix site install URL |
| `client.ConnectAPI.GetWordPressAuthUrl(ctx)` | Get WordPress.com OAuth connect URL |
| `client.ConnectAPI.GetYoutubeCaptions(ctx)` | Get a YouTube video transcript |
| `client.ConnectAPI.GetYoutubePlaylists(ctx)` | List YouTube playlists |
| `client.ConnectAPI.UpdateConnectCustomDomain(ctx)` | Turn a custom domain on or off for connect |
| `client.ConnectAPI.UpdateConnectWelcomeScreen(ctx)` | Save the welcome screen |
| `client.ConnectAPI.UpdateFacebookPage(ctx)` | Update Facebook page |
| `client.ConnectAPI.UpdateGmbLocation(ctx)` | Update Google Business Profile location |
| `client.ConnectAPI.UpdateLinkedInOrganization(ctx)` | Switch LinkedIn account type |
| `client.ConnectAPI.UpdateOAuthApp(ctx)` | Update an OAuth app |
| `client.ConnectAPI.UpdateOrgConnection(ctx)` | Update an organization connection |
| `client.ConnectAPI.UpdatePinterestBoards(ctx)` | Set default Pinterest board |
| `client.ConnectAPI.UpdateRedditSubreddits(ctx)` | Set default subreddit |
| `client.ConnectAPI.UpdateYoutubeDefaultPlaylist(ctx)` | Set default YouTube playlist |
| `client.ConnectAPI.DeleteConnectCustomDomain(ctx)` | Remove a custom domain |
| `client.ConnectAPI.DeleteOAuthApp(ctx)` | Remove an OAuth app |
| `client.ConnectAPI.DeleteOrgConnection(ctx)` | Delete an organization connection |
| `client.ConnectAPI.AddOrgConnectionMailbox(ctx)` | Add a mailbox from an organization connection |
| `client.ConnectAPI.AssignGoogleBusinessLocation(ctx)` | Assign Google Business Profile location to another profile |
| `client.ConnectAPI.CompleteMetaAdsBusinessLogin(ctx)` | Complete Meta business login |
| `client.ConnectAPI.CompleteTelegramConnect(ctx)` | Check Telegram status |
| `client.ConnectAPI.CompleteWhatsAppPhoneSelection(ctx)` | Complete number selection |
| `client.ConnectAPI.ConfigureTikTokAdsBrandIdentity(ctx)` | Set TikTok brand identity |
| `client.ConnectAPI.ConnectAdRollAdsCredentials(ctx)` | Connect AdRoll conversions |
| `client.ConnectAPI.ConnectAds(ctx)` | Connect ads for a platform |
| `client.ConnectAPI.ConnectAppLovinAdsCredentials(ctx)` | Connect an AppLovin account (not available yet) |
| `client.ConnectAPI.ConnectAttentiveCredentials(ctx)` | Connect an Attentive company |
| `client.ConnectAPI.ConnectAwinCredentials(ctx)` | Connect an Awin advertiser |
| `client.ConnectAPI.ConnectBlueskyCredentials(ctx)` | Connect Bluesky account |
| `client.ConnectAPI.ConnectChargebeeCredentials(ctx)` | Connect a Chargebee site |
| `client.ConnectAPI.ConnectCriteoAdsCredentials(ctx)` | Connect a Criteo partner |
| `client.ConnectAPI.ConnectCustomEndpointCredentials(ctx)` | Connect a custom endpoint |
| `client.ConnectAPI.ConnectDiscordChannel(ctx)` | Connect a Discord channel |
| `client.ConnectAPI.ConnectImpactCredentials(ctx)` | Connect an Impact program |
| `client.ConnectAPI.ConnectKlaviyoCredentials(ctx)` | Connect a Klaviyo account |
| `client.ConnectAPI.ConnectLineCredentials(ctx)` | Connect LINE Official Account |
| `client.ConnectAPI.ConnectMailchimpCredentials(ctx)` | Connect a Mailchimp account |
| `client.ConnectAPI.ConnectNextdoorAdsCredentials(ctx)` | Connect Nextdoor Ads conversions |
| `client.ConnectAPI.ConnectOpenAIAdsCredentials(ctx)` | Connect an OpenAI Ads account |
| `client.ConnectAPI.ConnectOutbrainAdsCredentials(ctx)` | Connect an Outbrain marketer |
| `client.ConnectAPI.ConnectPaddleCredentials(ctx)` | Connect a Paddle account |
| `client.ConnectAPI.ConnectQuoraAdsCredentials(ctx)` | Connect Quora Ads conversions |
| `client.ConnectAPI.ConnectShopifyWithToken(ctx)` | Connect a Shopify store with a custom-app Admin token |
| `client.ConnectAPI.ConnectSlackChannel(ctx)` | Connect a Slack channel |
| `client.ConnectAPI.ConnectSnapchatAdsCredentials(ctx)` | Connect a Snapchat Ads pixel |
| `client.ConnectAPI.ConnectSpotifyAdsCredentials(ctx)` | Connect Spotify Ads conversions |
| `client.ConnectAPI.ConnectTaboolaAdsCredentials(ctx)` | Connect a Taboola account |
| `client.ConnectAPI.ConnectTradeDeskAdsCredentials(ctx)` | Connect a Trade Desk tracking tag |
| `client.ConnectAPI.ConnectTradeDeskAdsPartner(ctx)` | Connect a Trade Desk partner for ads management |
| `client.ConnectAPI.ConnectWebflowWithSiteToken(ctx)` | Connect Webflow with a site API token |
| `client.ConnectAPI.ConnectWechatCredentials(ctx)` | Connect WeChat Official Account |
| `client.ConnectAPI.ConnectWhatsAppCredentials(ctx)` | Connect WhatsApp via credentials |
| `client.ConnectAPI.ConnectWhatsAppEmbeddedSignup(ctx)` | Connect WhatsApp from Embedded Signup |
| `client.ConnectAPI.ConnectWhopAdsCredentials(ctx)` | Connect a Whop account |
| `client.ConnectAPI.ConnectWordPressWithApplicationPassword(ctx)` | Connect self-hosted WordPress with an application password |
| `client.ConnectAPI.HandleOAuthCallback(ctx)` | Complete OAuth callback |
| `client.ConnectAPI.InitiateTelegramConnect(ctx)` | Connect Telegram directly |
| `client.ConnectAPI.ResyncPageWebhookSubscription(ctx)` | Re-subscribe an account to Zernio's webhooks |
| `client.ConnectAPI.SearchGoogleBusinessLocations(ctx)` | Search existing Google listings |
| `client.ConnectAPI.SelectCampaignManagerProfile(ctx)` | Connect the chosen Campaign Manager 360 profile |
| `client.ConnectAPI.SelectFacebookPage(ctx)` | Select Facebook page |
| `client.ConnectAPI.SelectGoogleAnalyticsProperty(ctx)` | Connect the chosen Google Analytics property |
| `client.ConnectAPI.SelectGoogleBusinessLocation(ctx)` | Select Google Business Profile location |
| `client.ConnectAPI.SelectGoogleSearchConsoleSite(ctx)` | Connect the chosen Search Console site |
| `client.ConnectAPI.SelectInstagramAccount(ctx)` | Select the Page whose Instagram account to connect |
| `client.ConnectAPI.SelectLinkedInOrganization(ctx)` | Select LinkedIn org |
| `client.ConnectAPI.SelectPinterestBoard(ctx)` | Select Pinterest board |
| `client.ConnectAPI.SelectSnapchatProfile(ctx)` | Select Snapchat profile |
| `client.ConnectAPI.SetRedditPostFlair(ctx)` | Set Reddit post flair |
| `client.ConnectAPI.StartMicrosoftAdminConsent(ctx)` | Admin-consent link for a Microsoft tenant |
| `client.ConnectAPI.TestOAuthApp(ctx)` | Check an OAuth app's keys |
| `client.ConnectAPI.VerifyConnectCustomDomain(ctx)` | Check a custom domain's DNS records now |
| `client.ConnectAPI.VerifyOrgConnection(ctx)` | Verify an organization connection |
| `client.ConnectAPI.VoteRedditThing(ctx)` | Vote on a Reddit post or comment |

### Reddit
| Method | Description |
|--------|-------------|
| `client.RedditSearchAPI.GetRedditFeed(ctx)` | Get subreddit feed |
| `client.RedditSearchAPI.GetRedditPostComments(ctx)` | Get the comments of a Reddit post |
| `client.RedditSearchAPI.SearchReddit(ctx)` | Search posts |

### Account Settings
| Method | Description |
|--------|-------------|
| `client.AccountSettingsAPI.ListFacebookAlbums(ctx)` | List a Facebook Page's photo albums |
| `client.AccountSettingsAPI.ListFacebookBlockedUsers(ctx)` | List the people blocked on a Facebook Page |
| `client.AccountSettingsAPI.GetFacebookPageImages(ctx)` | Get a Facebook Page's profile picture and cover |
| `client.AccountSettingsAPI.GetFacebookPageInfo(ctx)` | Get a Facebook Page's public info |
| `client.AccountSettingsAPI.GetInstagramIceBreakers(ctx)` | Get IG ice breakers |
| `client.AccountSettingsAPI.GetMessengerGetStarted(ctx)` | Get FB Get Started button |
| `client.AccountSettingsAPI.GetMessengerGreeting(ctx)` | Get FB greeting text |
| `client.AccountSettingsAPI.GetMessengerIceBreakers(ctx)` | Get FB ice breakers |
| `client.AccountSettingsAPI.GetMessengerMenu(ctx)` | Get persistent menu |
| `client.AccountSettingsAPI.GetTelegramCommands(ctx)` | Get TG bot commands |
| `client.AccountSettingsAPI.GetWechatServerConfig(ctx)` | Get WeChat server config |
| `client.AccountSettingsAPI.UpdateFacebookPageImages(ctx)` | Set a Facebook Page's profile picture or cover |
| `client.AccountSettingsAPI.UpdateFacebookPageInfo(ctx)` | Update a Facebook Page's public info |
| `client.AccountSettingsAPI.DeleteInstagramIceBreakers(ctx)` | Delete IG ice breakers |
| `client.AccountSettingsAPI.DeleteMessengerGetStarted(ctx)` | Delete FB Get Started button |
| `client.AccountSettingsAPI.DeleteMessengerGreeting(ctx)` | Delete FB greeting text |
| `client.AccountSettingsAPI.DeleteMessengerIceBreakers(ctx)` | Delete FB ice breakers |
| `client.AccountSettingsAPI.DeleteMessengerMenu(ctx)` | Delete persistent menu |
| `client.AccountSettingsAPI.DeleteTelegramCommands(ctx)` | Delete TG bot commands |
| `client.AccountSettingsAPI.BlockFacebookUser(ctx)` | Block a person on a Facebook Page |
| `client.AccountSettingsAPI.SetInstagramIceBreakers(ctx)` | Set IG ice breakers |
| `client.AccountSettingsAPI.SetMessengerGetStarted(ctx)` | Set FB Get Started button |
| `client.AccountSettingsAPI.SetMessengerGreeting(ctx)` | Set FB greeting text |
| `client.AccountSettingsAPI.SetMessengerIceBreakers(ctx)` | Set FB ice breakers |
| `client.AccountSettingsAPI.SetMessengerMenu(ctx)` | Set persistent menu |
| `client.AccountSettingsAPI.SetTelegramCommands(ctx)` | Set TG bot commands |
| `client.AccountSettingsAPI.UnblockFacebookUser(ctx)` | Unblock a person on a Facebook Page |

### Ad Accounts
| Method | Description |
|--------|-------------|
| `client.AdAccountsAPI.ListAccountCallAssets(ctx)` | List account call assets |
| `client.AdAccountsAPI.ListAccountCallouts(ctx)` | List account callouts |
| `client.AdAccountsAPI.ListAccountSitelinks(ctx)` | List account sitelinks |
| `client.AdAccountsAPI.ListAccountStructuredSnippets(ctx)` | List account snippets |
| `client.AdAccountsAPI.ListAdAccountUserInvitationApprovals(ctx)` | List invitations awaiting multi-party approval |
| `client.AdAccountsAPI.ListAdAccountUserInvitations(ctx)` | List user access invitations |
| `client.AdAccountsAPI.ListAdAccountUsers(ctx)` | Ad account users |
| `client.AdAccountsAPI.ListAdAccounts(ctx)` | List ad accounts |
| `client.AdAccountsAPI.ListAdLabels(ctx)` | List ad labels |
| `client.AdAccountsAPI.ListAdNegativeKeywordLists(ctx)` | List negative keyword lists |
| `client.AdAccountsAPI.ListAdStudies(ctx)` | A/B tests and lift studies |
| `client.AdAccountsAPI.ListAdsBusinessCenters(ctx)` | List TikTok Business Centers |
| `client.AdAccountsAPI.ListAdsInstagramAccounts(ctx)` | List Instagram ad identities |
| `client.AdAccountsAPI.ListAdsInstagramPosts(ctx)` | List Instagram posts to boost |
| `client.AdAccountsAPI.ListAdvertisableApplications(ctx)` | List advertisable apps |
| `client.AdAccountsAPI.ListCustomConversions(ctx)` | List custom conversions |
| `client.AdAccountsAPI.ListHighDemandPeriods(ctx)` | List high-demand periods |
| `client.AdAccountsAPI.ListManagedAdReviews(ctx)` | List the Zernio check of ads |
| `client.AdAccountsAPI.ListMetaBusinessUsers(ctx)` | Business users |
| `client.AdAccountsAPI.ListMetaBusinesses(ctx)` | Businesses list |
| `client.AdAccountsAPI.ListPageUsers(ctx)` | Page users of a business |
| `client.AdAccountsAPI.ListTikTokAdPixels(ctx)` | List TikTok ad pixels |
| `client.AdAccountsAPI.ListValueRuleSets(ctx)` | List value rule sets |
| `client.AdAccountsAPI.CreateAdAccount(ctx)` | Create ad account |
| `client.AdAccountsAPI.CreateAdLabel(ctx)` | Create a Google Ads label |
| `client.AdAccountsAPI.CreateAdNegativeKeywordList(ctx)` | Create a negative keyword list |
| `client.AdAccountsAPI.CreateCustomConversion(ctx)` | Create custom conversion |
| `client.AdAccountsAPI.CreateHighDemandPeriod(ctx)` | Schedule a budget increase |
| `client.AdAccountsAPI.CreateManagedAdAccountPagePortfolio(ctx)` | Create a business portfolio for the Page |
| `client.AdAccountsAPI.CreateManagedAdsDocumentUpload(ctx)` | Get an upload link for a verification document |
| `client.AdAccountsAPI.CreateManagedAdsEnrollment(ctx)` | Apply for ad accounts by Zernio |
| `client.AdAccountsAPI.CreateValueRuleSet(ctx)` | Create a value rule set |
| `client.AdAccountsAPI.CreateZernioManagedAdAccount(ctx)` | Open an ad account by Zernio |
| `client.AdAccountsAPI.GetAdAccountBilling(ctx)` | Get ad account billing |
| `client.AdAccountsAPI.GetAdAccountFinance(ctx)` | Ad account finances |
| `client.AdAccountsAPI.GetAdAccountHealth(ctx)` | Check an ad account before creating ads |
| `client.AdAccountsAPI.GetAdAccountHierarchy(ctx)` | Get manager account hierarchy |
| `client.AdAccountsAPI.GetAdAccountLiveEntities(ctx)` | Read an ad account's campaigns and ad sets live |
| `client.AdAccountsAPI.GetAdBudget(ctx)` | Get the ad budget of ad accounts by Zernio |
| `client.AdAccountsAPI.GetAdComments(ctx)` | List comments on an ad |
| `client.AdAccountsAPI.GetAdNegativeKeywordList(ctx)` | Get a negative keyword list |
| `client.AdAccountsAPI.GetAdSpendStatement(ctx)` | Get the ad spend statement |
| `client.AdAccountsAPI.GetAdsActivityLog(ctx)` | Ad account change / audit log |
| `client.AdAccountsAPI.GetDsaDefaults(ctx)` | Get ad account DSA defaults |
| `client.AdAccountsAPI.GetDsaRecommendations(ctx)` | Get DSA recommendations |
| `client.AdAccountsAPI.GetIosFourteenCampaignLimits(ctx)` | Get iOS 14 campaign limits |
| `client.AdAccountsAPI.GetManagedAdAccountPage(ctx)` | Get the Page step of a Meta ad account by Zernio |
| `client.AdAccountsAPI.GetManagedAdsCapabilities(ctx)` | What ad accounts by Zernio cannot run |
| `client.AdAccountsAPI.GetManagedAdsEnrollment(ctx)` | Get the application for ad accounts by Zernio |
| `client.AdAccountsAPI.GetManagedAppAuthorization(ctx)` | Check a Meta app's authorization of an ad account by Zernio |
| `client.AdAccountsAPI.GetManagedMerchantCenter(ctx)` | Get the Merchant Center of a Google ad account by Zernio |
| `client.AdAccountsAPI.GetValueRuleSet(ctx)` | Read a value rule set |
| `client.AdAccountsAPI.UpdateAccountCallAssets(ctx)` | Update account call assets |
| `client.AdAccountsAPI.UpdateAccountCallouts(ctx)` | Update account callouts |
| `client.AdAccountsAPI.UpdateAccountSitelinks(ctx)` | Update account sitelinks |
| `client.AdAccountsAPI.UpdateAccountStructuredSnippets(ctx)` | Update account snippets |
| `client.AdAccountsAPI.UpdateAdAccount(ctx)` | Update ad account settings |
| `client.AdAccountsAPI.UpdateAdAccountManagerLink(ctx)` | Accept, decline, cancel or end a manager link |
| `client.AdAccountsAPI.UpdateAdLabel(ctx)` | Update a Google Ads label |
| `client.AdAccountsAPI.UpdateAdNegativeKeywordList(ctx)` | Rename a negative keyword list |
| `client.AdAccountsAPI.UpdateManagedAdsEnrollment(ctx)` | Add verification details to the application |
| `client.AdAccountsAPI.UpdateValueRuleSet(ctx)` | Replace a value rule set |
| `client.AdAccountsAPI.DeleteAdComment(ctx)` | Delete an ad comment |
| `client.AdAccountsAPI.DeleteAdNegativeKeywordList(ctx)` | Delete a negative keyword list |
| `client.AdAccountsAPI.DeleteValueRuleSet(ctx)` | Delete a value rule set |
| `client.AdAccountsAPI.AddAccountCallAssets(ctx)` | Add account call assets |
| `client.AdAccountsAPI.AddAccountCallouts(ctx)` | Add account callouts |
| `client.AdAccountsAPI.AddAccountSitelinks(ctx)` | Add account sitelinks |
| `client.AdAccountsAPI.AddAccountStructuredSnippets(ctx)` | Add account snippets |
| `client.AdAccountsAPI.AnswerManagedAdsInfoRequest(ctx)` | Answer the review's request for a detail |
| `client.AdAccountsAPI.AskManagedAdsOwner(ctx)` | Ask an owner to finish the application |
| `client.AdAccountsAPI.AssignAdAccountUser(ctx)` | Assign a user to an ad account |
| `client.AdAccountsAPI.AssignPageUser(ctx)` | Assign a user to a Page |
| `client.AdAccountsAPI.AttachAdLabel(ctx)` | Attach a Google Ads label |
| `client.AdAccountsAPI.ChangeManagedAdsContactEmail(ctx)` | Deprecated; update a pending application's contact email without sending a code |
| `client.AdAccountsAPI.CheckManagedAdAccountPage(ctx)` | Re-check the Page step now |
| `client.AdAccountsAPI.CheckManagedMerchantCenter(ctx)` | Check the Merchant Center website now |
| `client.AdAccountsAPI.CloseManagedAdAccount(ctx)` | Close an ad account by Zernio |
| `client.AdAccountsAPI.ConnectManagedAdAccountConversions(ctx)` | Connect conversion tracking to an ad account by Zernio |
| `client.AdAccountsAPI.ConnectManagedAdAccountPage(ctx)` | Connect a Page to a Meta ad account by Zernio |
| `client.AdAccountsAPI.DetachAdLabel(ctx)` | Detach a Google Ads label |
| `client.AdAccountsAPI.DisputeManagedAdReview(ctx)` | Ask a person to review an ad |
| `client.AdAccountsAPI.EditAdNegativeKeywordListKeywords(ctx)` | Add or remove negative list keywords |
| `client.AdAccountsAPI.HideAdComment(ctx)` | Hide or unhide an ad comment |
| `client.AdAccountsAPI.InviteAdAccountToManager(ctx)` | Invite a client account to a manager |
| `client.AdAccountsAPI.InviteAdAccountUser(ctx)` | Invite a user to an ad account by email |
| `client.AdAccountsAPI.KeepManagedAdAccount(ctx)` | Keep an unused ad account by Zernio |
| `client.AdAccountsAPI.PauseManagedAdAccount(ctx)` | Pause an ad account by Zernio |
| `client.AdAccountsAPI.PrefillManagedAdsEnrollment(ctx)` | Look up the business in a public registry |
| `client.AdAccountsAPI.RecheckManagedAdReview(ctx)` | Ask for a recheck of a paused ad |
| `client.AdAccountsAPI.RemoveAccountCallAsset(ctx)` | Remove account call asset |
| `client.AdAccountsAPI.RemoveAccountCallout(ctx)` | Remove account callout |
| `client.AdAccountsAPI.RemoveAccountSitelink(ctx)` | Remove account sitelink |
| `client.AdAccountsAPI.RemoveAccountStructuredSnippet(ctx)` | Remove account snippet |
| `client.AdAccountsAPI.RemoveAdAccountUser(ctx)` | Remove a user from an ad account |
| `client.AdAccountsAPI.RemoveAdLabel(ctx)` | Remove a Google Ads label |
| `client.AdAccountsAPI.RemovePageUser(ctx)` | Remove a user from a Page |
| `client.AdAccountsAPI.ReplaceAdNegativeKeywordListKeywords(ctx)` | Replace negative list keywords |
| `client.AdAccountsAPI.ReplyToAdComment(ctx)` | Reply to an ad comment |
| `client.AdAccountsAPI.ResendManagedAdsVerification(ctx)` | Deprecated no-op; email verification codes are no longer sent |
| `client.AdAccountsAPI.ResumeManagedAdAccount(ctx)` | Resume an ad account by Zernio |
| `client.AdAccountsAPI.RevokeAdAccountUserInvitation(ctx)` | Revoke a user access invitation |
| `client.AdAccountsAPI.SetManagedAdAccountMonthlyCap(ctx)` | Set the monthly cap of an ad account by Zernio |
| `client.AdAccountsAPI.SetUpAdAccountBilling(ctx)` | Set up ad account billing (monthly invoicing) |
| `client.AdAccountsAPI.StartManagedMerchantCenter(ctx)` | Set up Merchant Center for a Google ad account by Zernio |
| `client.AdAccountsAPI.StopManagedAdAccountSpend(ctx)` | Stop all ad spend on an ad account by Zernio |
| `client.AdAccountsAPI.VerifyManagedAdsContactEmail(ctx)` | Deprecated no-op; email verification codes are no longer required |
| `client.AdAccountsAPI.WithdrawAdAccountUserInvitationApproval(ctx)` | Withdraw an invitation awaiting multi-party approval |

### Ad Audiences
| Method | Description |
|--------|-------------|
| `client.AdAudiencesAPI.ListAdAudiences(ctx)` | List custom audiences |
| `client.AdAudiencesAPI.ListMetaSavedAudiences(ctx)` | List Meta saved audiences |
| `client.AdAudiencesAPI.CreateAdAudience(ctx)` | Create custom audience |
| `client.AdAudiencesAPI.GetAdAudience(ctx)` | Get audience details |
| `client.AdAudiencesAPI.GetMetaSavedAudience(ctx)` | Read a Meta saved audience |
| `client.AdAudiencesAPI.UpdateAdAudience(ctx)` | Update an audience |
| `client.AdAudiencesAPI.DeleteAdAudience(ctx)` | Delete custom audience |
| `client.AdAudiencesAPI.AddUsersToAdAudience(ctx)` | Add users to audience |
| `client.AdAudiencesAPI.RemoveUsersFromAdAudience(ctx)` | Remove users from audience |
| `client.AdAudiencesAPI.ReplaceAdAudienceCompanies(ctx)` | Replace audience companies |

### Ad Campaign Results
| Method | Description |
|--------|-------------|
| `client.AdCampaignResultsAPI.ListCampaignResultConversionActions(ctx)` | List Google conversion actions for formulas |
| `client.AdCampaignResultsAPI.ListCampaignResultMetrics(ctx)` | List your result metrics |
| `client.AdCampaignResultsAPI.ListCampaignResults(ctx)` | List your results per campaign |
| `client.AdCampaignResultsAPI.GetCampaignResultEvents(ctx)` | List the events that count as campaign results |
| `client.AdCampaignResultsAPI.GetCampaignResultProfit(ctx)` | Get your profit setting |
| `client.AdCampaignResultsAPI.GetCampaignResultsTotals(ctx)` | Get your results totals |
| `client.AdCampaignResultsAPI.GetCampaignResultsUpload(ctx)` | Check a results upload |
| `client.AdCampaignResultsAPI.GetTagNewAds(ctx)` | Get the Tag new ads setting |
| `client.AdCampaignResultsAPI.DeleteCampaignResultMetric(ctx)` | Delete a formula |
| `client.AdCampaignResultsAPI.SetCampaignResultEvents(ctx)` | Choose the events that count as campaign results |
| `client.AdCampaignResultsAPI.SetCampaignResultMetric(ctx)` | Name a result metric or define a formula |
| `client.AdCampaignResultsAPI.SetCampaignResultProfit(ctx)` | Set your margin and cost per order |
| `client.AdCampaignResultsAPI.SetTagNewAds(ctx)` | Turn Tag new ads on or off |
| `client.AdCampaignResultsAPI.UploadCampaignResults(ctx)` | Upload your results per campaign |

### Ad Campaigns
| Method | Description |
|--------|-------------|
| `client.AdCampaignsAPI.ListAdCampaigns(ctx)` | List campaigns |
| `client.AdCampaignsAPI.ListAdGroupAssets(ctx)` | List ad-group assets |
| `client.AdCampaignsAPI.ListAdKeywords(ctx)` | List Search keywords |
| `client.AdCampaignsAPI.ListAdSets(ctx)` | List ad sets |
| `client.AdCampaignsAPI.ListAds(ctx)` | List ads |
| `client.AdCampaignsAPI.ListAdsAlerts(ctx)` | List ads that need attention |
| `client.AdCampaignsAPI.ListAdsByPerformance(ctx)` | Rank ads by performance |
| `client.AdCampaignsAPI.ListBidStrategies(ctx)` | List portfolio bid strategies |
| `client.AdCampaignsAPI.ListCampaignAssets(ctx)` | List campaign assets |
| `client.AdCampaignsAPI.ListCampaignNegativeKeywordLists(ctx)` | List campaign negative lists |
| `client.AdCampaignsAPI.ListCampaignNegativeKeywords(ctx)` | List campaign-level negative keywords |
| `client.AdCampaignsAPI.ListGoogleAssetGroups(ctx)` | List Performance Max asset groups |
| `client.AdCampaignsAPI.ListGoogleRecommendations(ctx)` | List Google Ads recommendations |
| `client.AdCampaignsAPI.ListSharedBudgets(ctx)` | List shared budgets |
| `client.AdCampaignsAPI.ListTikTokSmartPlusReviews(ctx)` | Review status of every TikTok Smart+ ad of an advertiser |
| `client.AdCampaignsAPI.BulkUpdateAdCampaignStatus(ctx)` | Pause or resume many campaigns |
| `client.AdCampaignsAPI.CreateAdCampaign(ctx)` | Create a standalone campaign |
| `client.AdCampaignsAPI.CreateAdSet(ctx)` | Create a standalone ad group |
| `client.AdCampaignsAPI.CreateBidStrategy(ctx)` | Create portfolio bid strategy |
| `client.AdCampaignsAPI.CreateGoogleAssetGroup(ctx)` | Create a Performance Max asset group |
| `client.AdCampaignsAPI.CreateSharedBudget(ctx)` | Create a shared budget |
| `client.AdCampaignsAPI.CreateStandaloneAd(ctx)` | Create standalone ad |
| `client.AdCampaignsAPI.GetAd(ctx)` | Get ad details |
| `client.AdCampaignsAPI.GetAdCampaignDetails(ctx)` | Get live campaign details |
| `client.AdCampaignsAPI.GetAdReview(ctx)` | Read the platform's review verdict for an ad |
| `client.AdCampaignsAPI.GetAdSetDetails(ctx)` | Get live ad-set details |
| `client.AdCampaignsAPI.GetAdSetTargeting(ctx)` | Read an ad group's targeting and schedule |
| `client.AdCampaignsAPI.GetAdTree(ctx)` | Get campaign tree |
| `client.AdCampaignsAPI.GetAdsTimeline(ctx)` | Get daily account metrics |
| `client.AdCampaignsAPI.GetCampaignAdSchedule(ctx)` | Read a campaign's ad schedule (dayparting) |
| `client.AdCampaignsAPI.GetCampaignBidding(ctx)` | Read a campaign's current bidding |
| `client.AdCampaignsAPI.GetCampaignConversionGoals(ctx)` | Get campaign conversion goals |
| `client.AdCampaignsAPI.GetCampaignTargeting(ctx)` | Read a Google campaign's device, location, excluded location, language, and user list targeting |
| `client.AdCampaignsAPI.GetGoogleAssetGroup(ctx)` | Get a Performance Max asset group |
| `client.AdCampaignsAPI.GetTikTokSmartPlusAdReview(ctx)` | Review status of each creative in a TikTok Smart+ ad |
| `client.AdCampaignsAPI.UpdateAd(ctx)` | Update ad |
| `client.AdCampaignsAPI.UpdateAdCampaign(ctx)` | Update a campaign |
| `client.AdCampaignsAPI.UpdateAdCampaignStatus(ctx)` | Pause or resume a campaign |
| `client.AdCampaignsAPI.UpdateAdGroupAssets(ctx)` | Update ad-group assets |
| `client.AdCampaignsAPI.UpdateAdKeyword(ctx)` | Update a Search keyword |
| `client.AdCampaignsAPI.UpdateAdSet(ctx)` | Update an ad set |
| `client.AdCampaignsAPI.UpdateAdSetStatus(ctx)` | Pause or resume a single ad set |
| `client.AdCampaignsAPI.UpdateAdStatus(ctx)` | Pause or resume a single ad |
| `client.AdCampaignsAPI.UpdateBidStrategy(ctx)` | Update portfolio bid strategy |
| `client.AdCampaignsAPI.UpdateCampaignAdSchedule(ctx)` | Replace a campaign's ad schedule (dayparting) |
| `client.AdCampaignsAPI.UpdateCampaignAssets(ctx)` | Update campaign assets |
| `client.AdCampaignsAPI.UpdateCampaignConversionGoals(ctx)` | Update campaign conversion goals |
| `client.AdCampaignsAPI.UpdateCampaignTargeting(ctx)` | Edit a Google campaign's device, location, excluded location, language, user list, or audience mode targeting |
| `client.AdCampaignsAPI.UpdateGoogleAssetGroup(ctx)` | Update a Performance Max asset group |
| `client.AdCampaignsAPI.DeleteAd(ctx)` | Cancel an ad |
| `client.AdCampaignsAPI.DeleteAdCampaign(ctx)` | Delete a campaign |
| `client.AdCampaignsAPI.DeleteAdSet(ctx)` | Delete an ad set |
| `client.AdCampaignsAPI.AddAdKeywords(ctx)` | Add Search ad-group keywords |
| `client.AdCampaignsAPI.ApplyGoogleRecommendations(ctx)` | Apply Google Ads recommendations |
| `client.AdCampaignsAPI.AttachAdGroupAssets(ctx)` | Attach ad-group assets |
| `client.AdCampaignsAPI.AttachCampaignAssets(ctx)` | Attach campaign assets |
| `client.AdCampaignsAPI.BoostPost(ctx)` | Boost post as ad |
| `client.AdCampaignsAPI.DismissAdsAlert(ctx)` | Dismiss an ads alert |
| `client.AdCampaignsAPI.DismissGoogleRecommendations(ctx)` | Dismiss Google Ads recommendations |
| `client.AdCampaignsAPI.DuplicateAd(ctx)` | Duplicate an ad |
| `client.AdCampaignsAPI.DuplicateAdCampaign(ctx)` | Duplicate a campaign |
| `client.AdCampaignsAPI.DuplicateAdSet(ctx)` | Duplicate an ad set |
| `client.AdCampaignsAPI.EditCampaignNegativeKeywordLists(ctx)` | Attach or detach campaign negative lists |
| `client.AdCampaignsAPI.EditCampaignNegativeKeywords(ctx)` | Add or remove campaign-level negative keywords |
| `client.AdCampaignsAPI.EditGoogleAssetGroupAssets(ctx)` | Link or unlink asset group assets |
| `client.AdCampaignsAPI.RemoveAdGroupAssets(ctx)` | Remove ad-group assets |
| `client.AdCampaignsAPI.RemoveAdKeyword(ctx)` | Remove a Search keyword |
| `client.AdCampaignsAPI.RemoveCampaignAssets(ctx)` | Remove campaign assets |
| `client.AdCampaignsAPI.RemoveGoogleAssetGroup(ctx)` | Remove a Performance Max asset group |
| `client.AdCampaignsAPI.ReplaceCampaignNegativeKeywordLists(ctx)` | Replace campaign negative lists |
| `client.AdCampaignsAPI.ReplaceCampaignNegativeKeywords(ctx)` | Replace campaign-level negative keywords |
| `client.AdCampaignsAPI.ReplaceGoogleListingGroupFilters(ctx)` | Replace an asset group's listing-group tree |

### Ad Changes
| Method | Description |
|--------|-------------|
| `client.AdChangesAPI.ListAdChanges(ctx)` | List staged ad changes |
| `client.AdChangesAPI.GetAdChange(ctx)` | Get a staged ad change |
| `client.AdChangesAPI.UpdateAdChange(ctx)` | Edit or refresh a staged ad change |
| `client.AdChangesAPI.ConfirmAdChange(ctx)` | Confirm a staged ad change |
| `client.AdChangesAPI.DiscardAdChange(ctx)` | Discard a staged ad change |
| `client.AdChangesAPI.RestageAdChange(ctx)` | Stage a failed ad change again |

### Ad Creatives
| Method | Description |
|--------|-------------|
| `client.AdCreativesAPI.ListAdCreatives(ctx)` | Creative library |
| `client.AdCreativesAPI.ListAdImages(ctx)` | Ad image library |
| `client.AdCreativesAPI.ListAdVideos(ctx)` | Ad video library |
| `client.AdCreativesAPI.ListAdsTikTokIdentities(ctx)` | List TikTok ad identities |
| `client.AdCreativesAPI.ListPartnershipAdContent(ctx)` | List partnership ad content |
| `client.AdCreativesAPI.ListPartnershipAdPermissions(ctx)` | List partnership permissions |
| `client.AdCreativesAPI.ListPartnershipBoostAccess(ctx)` | List brands allowed to boost a post |
| `client.AdCreativesAPI.ListPartnershipCreatorPosts(ctx)` | List creator posts |
| `client.AdCreativesAPI.CreateAdCreative(ctx)` | Create a standalone creative |
| `client.AdCreativesAPI.CreatePartnershipAdCode(ctx)` | Create a partnership ad code |
| `client.AdCreativesAPI.GetAdCreative(ctx)` | Creative details |
| `client.AdCreativesAPI.GetAdMedia(ctx)` | Direct video and image URLs for an ad |
| `client.AdCreativesAPI.GetAdPreviews(ctx)` | Render previews of an existing ad |
| `client.AdCreativesAPI.GetAdVideoStatus(ctx)` | Get ad video processing status |
| `client.AdCreativesAPI.UpdateAdCreative(ctx)` | Rename a creative |
| `client.AdCreativesAPI.DeleteAdCreative(ctx)` | Delete a creative |
| `client.AdCreativesAPI.DeleteAdVideo(ctx)` | Delete an ad video |
| `client.AdCreativesAPI.DeletePartnershipAdCode(ctx)` | Delete a partnership ad code |
| `client.AdCreativesAPI.ApprovePartnershipCreator(ctx)` | Approve a creator |
| `client.AdCreativesAPI.CheckPartnershipApprovedCreators(ctx)` | Check approved creators |
| `client.AdCreativesAPI.GenerateAdPreviews(ctx)` | Render pre-create ad previews |
| `client.AdCreativesAPI.RemovePartnershipApprovedCreator(ctx)` | Remove an approved creator |
| `client.AdCreativesAPI.SetPartnershipAdPermission(ctx)` | Set partnership permission |
| `client.AdCreativesAPI.SetPartnershipBoostAccess(ctx)` | Allow or stop a brand boosting a post |
| `client.AdCreativesAPI.UploadAdImage(ctx)` | Upload an ad image from base64 |
| `client.AdCreativesAPI.UploadAdVideo(ctx)` | Upload an ad video |

### Ad Insights
| Method | Description |
|--------|-------------|
| `client.AdInsightsAPI.ListLocalServicesLeadConversations(ctx)` | List lead conversations |
| `client.AdInsightsAPI.ListLocalServicesLeads(ctx)` | Google Local Services Ads leads |
| `client.AdInsightsAPI.CreateAdInsightsReport(ctx)` | Submit async insights report |
| `client.AdInsightsAPI.GetAdAnalytics(ctx)` | Get ad analytics |
| `client.AdInsightsAPI.GetAdInsightsReport(ctx)` | Poll an async insights report run |
| `client.AdInsightsAPI.GetAdsSearchTerms(ctx)` | Search terms report |
| `client.AdInsightsAPI.GetCampaignAnalytics(ctx)` | Get campaign analytics |
| `client.AdInsightsAPI.GetTikTokSmartPlusMaterialReport(ctx)` | Per-creative performance inside TikTok Smart+ ads |
| `client.AdInsightsAPI.GenerateKeywordHistoricalMetrics(ctx)` | Get historical keyword metrics |
| `client.AdInsightsAPI.GenerateKeywordIdeas(ctx)` | Generate keyword ideas |
| `client.AdInsightsAPI.QueryAdInsights(ctx)` | Flexible live insights query |

### Ad Library
| Method | Description |
|--------|-------------|
| `client.AdLibraryAPI.SearchAdLibrary(ctx)` | Search the public Ad Library |

### Ad Rules
| Method | Description |
|--------|-------------|
| `client.AdRulesAPI.ListAdAccountRuleAlerts(ctx)` | List an ad account's open alerts |
| `client.AdRulesAPI.ListAdRuleActivity(ctx)` | List every change ad rules made |
| `client.AdRulesAPI.ListAdRuleAlerts(ctx)` | List a rule's alerts |
| `client.AdRulesAPI.ListAdRuleRuns(ctx)` | List an ad rule's runs |
| `client.AdRulesAPI.ListAdRuleTemplates(ctx)` | List ready-made ad rules |
| `client.AdRulesAPI.ListAdRules(ctx)` | List ad rules |
| `client.AdRulesAPI.CreateAdRule(ctx)` | Create an ad rule |
| `client.AdRulesAPI.GetAdRule(ctx)` | Get an ad rule |
| `client.AdRulesAPI.GetAdRuleHourlyWindows(ctx)` | Check whether an ad account has hourly windows |
| `client.AdRulesAPI.UpdateAdRule(ctx)` | Update an ad rule |
| `client.AdRulesAPI.DeleteAdRule(ctx)` | Delete an ad rule |
| `client.AdRulesAPI.PreviewAdRule(ctx)` | Preview an ad rule |
| `client.AdRulesAPI.UndoAdRuleActivity(ctx)` | Undo a change an ad rule made |

### Ad Targeting
| Method | Description |
|--------|-------------|
| `client.AdTargetingAPI.GetLinkedInBidPricing(ctx)` | Suggested bid and budget bounds |
| `client.AdTargetingAPI.GetLinkedInSupplyForecast(ctx)` | Forecast ad delivery |
| `client.AdTargetingAPI.BrowseAdTargeting(ctx)` | Browse targeting categories |
| `client.AdTargetingAPI.EstimateAdReach(ctx)` | Estimate audience reach |
| `client.AdTargetingAPI.SearchAdInterests(ctx)` | Search targeting interests |
| `client.AdTargetingAPI.SearchAdTargeting(ctx)` | Search targeting options |

### Automations
| Method | Description |
|--------|-------------|
| `client.AutomationsAPI.ListAiProviderKeys(ctx)` | List AI provider keys |
| `client.AutomationsAPI.ListAutomationActions(ctx)` | List automation actions |
| `client.AutomationsAPI.ListAutomationApprovals(ctx)` | List an automation's approval requests |
| `client.AutomationsAPI.ListAutomationChecks(ctx)` | List an automation's checks |
| `client.AutomationsAPI.ListAutomationRuns(ctx)` | List an automation's runs |
| `client.AutomationsAPI.ListAutomationTemplates(ctx)` | List automation templates |
| `client.AutomationsAPI.ListAutomations(ctx)` | List automations |
| `client.AutomationsAPI.CreateAutomation(ctx)` | Create an automation |
| `client.AutomationsAPI.CreateAutomationTemplate(ctx)` | Create an automation template |
| `client.AutomationsAPI.GetAutomation(ctx)` | Get an automation |
| `client.AutomationsAPI.GetAutomationApproval(ctx)` | Get an approval request |
| `client.AutomationsAPI.GetAutomationCatalog(ctx)` | Get the automations catalog |
| `client.AutomationsAPI.GetAutomationControls(ctx)` | Get automation controls |
| `client.AutomationsAPI.GetAutomationRun(ctx)` | Get one run of an automation |
| `client.AutomationsAPI.GetAutomationTemplate(ctx)` | Get an automation template |
| `client.AutomationsAPI.GetAutomationTestSample(ctx)` | Get a sample test body for an automation |
| `client.AutomationsAPI.GetSharedAutomationTemplate(ctx)` | Get a shared automation template |
| `client.AutomationsAPI.GetZernioAutomationTemplate(ctx)` | Get a Zernio automation template |
| `client.AutomationsAPI.UpdateAiProviderFallback(ctx)` | Let members use the workspace's AI keys |
| `client.AutomationsAPI.UpdateAutomation(ctx)` | Edit an automation |
| `client.AutomationsAPI.UpdateAutomationAdAccountControls(ctx)` | Update one ad account's controls |
| `client.AutomationsAPI.UpdateAutomationControls(ctx)` | Turn every ad automation off or on |
| `client.AutomationsAPI.UpdateAutomationTemplate(ctx)` | Update an automation template |
| `client.AutomationsAPI.DeleteAiProviderKey(ctx)` | Remove an AI provider key |
| `client.AutomationsAPI.DeleteAutomation(ctx)` | Delete an automation |
| `client.AutomationsAPI.DeleteAutomationTemplate(ctx)` | Delete an automation template |
| `client.AutomationsAPI.ActivateAutomation(ctx)` | Turn an automation on |
| `client.AutomationsAPI.ApproveAutomationApproval(ctx)` | Approve an approval request |
| `client.AutomationsAPI.BacktestAutomation(ctx)` | Backtest a saved automation |
| `client.AutomationsAPI.BacktestAutomationDraft(ctx)` | Backtest an unsaved automation |
| `client.AutomationsAPI.InstallAutomationTemplate(ctx)` | Install an automation template |
| `client.AutomationsAPI.InstallSharedAutomationTemplate(ctx)` | Install a shared automation template |
| `client.AutomationsAPI.InstallZernioAutomationTemplate(ctx)` | Install a Zernio automation template |
| `client.AutomationsAPI.PauseAutomation(ctx)` | Turn an automation off |
| `client.AutomationsAPI.PreviewAutomation(ctx)` | Preview a saved automation |
| `client.AutomationsAPI.PreviewAutomationDraft(ctx)` | Preview an unsaved automation |
| `client.AutomationsAPI.RejectAutomationApproval(ctx)` | Reject an approval request |
| `client.AutomationsAPI.SetAiProviderKey(ctx)` | Set an AI provider key |
| `client.AutomationsAPI.TakeOverAutomation(ctx)` | Take over an automation |
| `client.AutomationsAPI.TestAutomation(ctx)` | Test an automation on a sample event |

### Blogs
| Method | Description |
|--------|-------------|
| `client.BlogsAPI.ListBlogArticles(ctx)` | List blog articles |
| `client.BlogsAPI.ListBlogs(ctx)` | List blogs |
| `client.BlogsAPI.CreateBlog(ctx)` | Create a blog |
| `client.BlogsAPI.CreateBlogArticle(ctx)` | Create a blog article |
| `client.BlogsAPI.GetBlog(ctx)` | Get a blog |
| `client.BlogsAPI.GetBlogArticle(ctx)` | Get a blog article |
| `client.BlogsAPI.UpdateBlog(ctx)` | Update a blog |
| `client.BlogsAPI.UpdateBlogArticle(ctx)` | Update a blog article |
| `client.BlogsAPI.DeleteBlog(ctx)` | Delete a blog |
| `client.BlogsAPI.DeleteBlogArticle(ctx)` | Delete a blog article |

### Branded Calling
| Method | Description |
|--------|-------------|
| `client.BrandedCallingAPI.ListBrandedCallingCallReasons(ctx)` | List pre-approved call reasons |
| `client.BrandedCallingAPI.ListBrandedCallingEnterprises(ctx)` | List registered businesses |
| `client.BrandedCallingAPI.ListBrandedCallingIdentities(ctx)` | List caller identities |
| `client.BrandedCallingAPI.ListBrandedCallingIdentityNumbers(ctx)` | List the numbers on a caller identity |
| `client.BrandedCallingAPI.CreateBrandedCallingEnterprise(ctx)` | Register a business for Branded Calling |
| `client.BrandedCallingAPI.CreateBrandedCallingIdentity(ctx)` | Create a caller identity |
| `client.BrandedCallingAPI.GetBrandedCallingEnterprise(ctx)` | Get a registered business |
| `client.BrandedCallingAPI.GetBrandedCallingIdentity(ctx)` | Get a caller identity |
| `client.BrandedCallingAPI.UpdateBrandedCallingIdentity(ctx)` | Edit or resubmit a caller identity |
| `client.BrandedCallingAPI.DeleteBrandedCallingEnterprise(ctx)` | Delete a registered business |
| `client.BrandedCallingAPI.DeleteBrandedCallingIdentity(ctx)` | Delete a caller identity |
| `client.BrandedCallingAPI.AttachBrandedCallingNumbers(ctx)` | Attach numbers to a verified identity |
| `client.BrandedCallingAPI.ConfirmBrandedCallingAuthorizerEmail(ctx)` | Confirm the authorizer's code |
| `client.BrandedCallingAPI.DetachBrandedCallingNumbers(ctx)` | Detach numbers from an identity |
| `client.BrandedCallingAPI.PreflightBrandedCallingIdentity(ctx)` | Dry-run a caller identity before creating it |
| `client.BrandedCallingAPI.ResendBrandedCallingAuthorizerCode(ctx)` | Resend the authorizer's code |
| `client.BrandedCallingAPI.ShareBrandedCallingIdentityForm(ctx)` | Create a caller identity share link |

### Broadcasts
| Method | Description |
|--------|-------------|
| `client.BroadcastsAPI.ListBroadcastRecipients(ctx)` | List broadcast recipients |
| `client.BroadcastsAPI.ListBroadcasts(ctx)` | List broadcasts |
| `client.BroadcastsAPI.CreateBroadcast(ctx)` | Create broadcast draft |
| `client.BroadcastsAPI.GetBroadcast(ctx)` | Get broadcast details |
| `client.BroadcastsAPI.UpdateBroadcast(ctx)` | Update broadcast |
| `client.BroadcastsAPI.DeleteBroadcast(ctx)` | Delete broadcast |
| `client.BroadcastsAPI.AddBroadcastRecipients(ctx)` | Add recipients to a broadcast |
| `client.BroadcastsAPI.CancelBroadcast(ctx)` | Cancel broadcast |
| `client.BroadcastsAPI.ScheduleBroadcast(ctx)` | Schedule broadcast for later |
| `client.BroadcastsAPI.SendBroadcast(ctx)` | Send broadcast now |

### Business Agent
| Method | Description |
|--------|-------------|
| `client.BusinessAgentAPI.ListBusinessAgentAllowlist(ctx)` | List allowlisted consumers |
| `client.BusinessAgentAPI.ListBusinessAgentConnectorTools(ctx)` | List connector tools |
| `client.BusinessAgentAPI.ListBusinessAgentConnectors(ctx)` | List connectors |
| `client.BusinessAgentAPI.ListBusinessAgentFaqs(ctx)` | List FAQs |
| `client.BusinessAgentAPI.ListBusinessAgentFiles(ctx)` | List knowledge files |
| `client.BusinessAgentAPI.ListBusinessAgentSettings(ctx)` | List agent settings |
| `client.BusinessAgentAPI.ListBusinessAgentSkills(ctx)` | List skills |
| `client.BusinessAgentAPI.ListBusinessAgentUiSkills(ctx)` | List UI skills |
| `client.BusinessAgentAPI.ListBusinessAgentWebsites(ctx)` | List crawled websites |
| `client.BusinessAgentAPI.CreateBusinessAgentConnector(ctx)` | Create a connector |
| `client.BusinessAgentAPI.CreateBusinessAgentConnectorTool(ctx)` | Create a connector tool |
| `client.BusinessAgentAPI.CreateBusinessAgentFaq(ctx)` | Create a FAQ |
| `client.BusinessAgentAPI.CreateBusinessAgentSkill(ctx)` | Create a skill |
| `client.BusinessAgentAPI.CreateBusinessAgentUiSkill(ctx)` | Create a UI skill |
| `client.BusinessAgentAPI.GetBusinessAgentBudget(ctx)` | Get usage budgets |
| `client.BusinessAgentAPI.GetBusinessAgentBusinessInformation(ctx)` | Get business information |
| `client.BusinessAgentAPI.GetBusinessAgentConnector(ctx)` | Get a connector |
| `client.BusinessAgentAPI.GetBusinessAgentConnectorLogs(ctx)` | Get connector failure logs |
| `client.BusinessAgentAPI.GetBusinessAgentConnectorTool(ctx)` | Get a connector tool |
| `client.BusinessAgentAPI.GetBusinessAgentEvent(ctx)` | Get a business event status |
| `client.BusinessAgentAPI.GetBusinessAgentFaq(ctx)` | Get a FAQ |
| `client.BusinessAgentAPI.GetBusinessAgentFile(ctx)` | Get a knowledge file |
| `client.BusinessAgentAPI.GetBusinessAgentSkill(ctx)` | Get a skill |
| `client.BusinessAgentAPI.GetBusinessAgentStatus(ctx)` | Get agent setup status |
| `client.BusinessAgentAPI.GetBusinessAgentUiSkill(ctx)` | Get a UI skill |
| `client.BusinessAgentAPI.GetBusinessAgentWebsite(ctx)` | Get a crawled website |
| `client.BusinessAgentAPI.UpdateBusinessAgentConnector(ctx)` | Update a connector |
| `client.BusinessAgentAPI.UpdateBusinessAgentConnectorTool(ctx)` | Update a connector tool |
| `client.BusinessAgentAPI.UpdateBusinessAgentFaq(ctx)` | Update a FAQ |
| `client.BusinessAgentAPI.UpdateBusinessAgentSettings(ctx)` | Update agent settings |
| `client.BusinessAgentAPI.UpdateBusinessAgentSkill(ctx)` | Update a skill |
| `client.BusinessAgentAPI.UpdateBusinessAgentUiSkill(ctx)` | Update a UI skill |
| `client.BusinessAgentAPI.UpdateBusinessAgentWebsite(ctx)` | Update a crawled website |
| `client.BusinessAgentAPI.DeleteBusinessAgentConnector(ctx)` | Delete a connector |
| `client.BusinessAgentAPI.DeleteBusinessAgentConnectorTool(ctx)` | Delete a connector tool |
| `client.BusinessAgentAPI.DeleteBusinessAgentFaq(ctx)` | Delete a FAQ |
| `client.BusinessAgentAPI.DeleteBusinessAgentFile(ctx)` | Delete a knowledge file |
| `client.BusinessAgentAPI.DeleteBusinessAgentSkill(ctx)` | Delete a skill |
| `client.BusinessAgentAPI.DeleteBusinessAgentUiSkill(ctx)` | Delete a UI skill |
| `client.BusinessAgentAPI.DeleteBusinessAgentWebsite(ctx)` | Remove a crawled website |
| `client.BusinessAgentAPI.AddBusinessAgentAllowlistEntry(ctx)` | Allowlist a consumer |
| `client.BusinessAgentAPI.AddBusinessAgentWebsite(ctx)` | Add a website to crawl |
| `client.BusinessAgentAPI.OnboardBusinessAgent(ctx)` | Create the agent |
| `client.BusinessAgentAPI.ReadBusinessAgentEvals(ctx)` | Read evaluation data |
| `client.BusinessAgentAPI.RefreshBusinessAgentConnectorTools(ctx)` | Refresh MCP connector tools |
| `client.BusinessAgentAPI.RemoveBusinessAgentAllowlistEntry(ctx)` | Remove an allowlisted consumer |
| `client.BusinessAgentAPI.ReplaceBusinessAgentBudget(ctx)` | Replace usage budgets |
| `client.BusinessAgentAPI.ReplaceBusinessAgentBusinessInformation(ctx)` | Replace business information |
| `client.BusinessAgentAPI.ResetBusinessAgentBusinessInformation(ctx)` | Reset business information |
| `client.BusinessAgentAPI.RunBusinessAgentConnectorTool(ctx)` | Run a connector tool once |
| `client.BusinessAgentAPI.SendBusinessAgentEvent(ctx)` | Send a business event |
| `client.BusinessAgentAPI.SendBusinessAgentTestMessage(ctx)` | Send a test message |
| `client.BusinessAgentAPI.SetBusinessAgentConnectorCredentials(ctx)` | Set connector credentials |
| `client.BusinessAgentAPI.StartBusinessAgentEvalRun(ctx)` | Start an evaluation run |
| `client.BusinessAgentAPI.UploadBusinessAgentFile(ctx)` | Upload a knowledge file |

### CRM
| Method | Description |
|--------|-------------|
| `client.CRMAPI.ListCrmDeals(ctx)` | List CRM deals |
| `client.CRMAPI.ListCrmOwners(ctx)` | List CRM owners |
| `client.CRMAPI.CreateCrmActivity(ctx)` | Log a CRM activity |
| `client.CRMAPI.CreateCrmContact(ctx)` | Create a CRM contact |
| `client.CRMAPI.GetCrmContact(ctx)` | Get a CRM contact |
| `client.CRMAPI.GetCrmDeal(ctx)` | Get a CRM deal |
| `client.CRMAPI.UpdateCrmContact(ctx)` | Update a CRM contact |
| `client.CRMAPI.UpdateCrmDeal(ctx)` | Update a CRM deal |
| `client.CRMAPI.SearchCrmContacts(ctx)` | Search CRM contacts |

### Calendar
| Method | Description |
|--------|-------------|
| `client.CalendarAPI.ListCalendarEventInstances(ctx)` | List the occurrences of a recurring event |
| `client.CalendarAPI.ListCalendarEvents(ctx)` | List events in a window |
| `client.CalendarAPI.ListCalendars(ctx)` | List calendars |
| `client.CalendarAPI.CreateCalendarEvent(ctx)` | Create an event |
| `client.CalendarAPI.GetCalendarEvent(ctx)` | Get an event |
| `client.CalendarAPI.UpdateCalendarEvent(ctx)` | Update an event |
| `client.CalendarAPI.DeleteCalendarEvent(ctx)` | Delete an event |
| `client.CalendarAPI.CalendarAvailability(ctx)` | Find meeting slots across accounts |
| `client.CalendarAPI.CalendarFreeBusy(ctx)` | Busy blocks for one or more accounts |
| `client.CalendarAPI.RsvpCalendarEvent(ctx)` | Respond to an invitation |

### Calls
| Method | Description |
|--------|-------------|
| `client.CallsAPI.ListCalls(ctx)` | List all calls (unified history) |
| `client.CallsAPI.GetCall(ctx)` | Get a call (any channel) |
| `client.CallsAPI.GetCallRecording(ctx)` | Get a call recording |

### Changelog
| Method | Description |
|--------|-------------|
| `client.ChangelogAPI.ListChangelog(ctx)` | List API changelog entries |

### Comment Automations
| Method | Description |
|--------|-------------|
| `client.CommentAutomationsAPI.ListCommentAutomationLogs(ctx)` | List automation logs |
| `client.CommentAutomationsAPI.ListCommentAutomations(ctx)` | List comment-to-DM automations |
| `client.CommentAutomationsAPI.CreateCommentAutomation(ctx)` | Create comment-to-DM automation |
| `client.CommentAutomationsAPI.GetCommentAutomation(ctx)` | Get automation details |
| `client.CommentAutomationsAPI.GetCommentLinkTracking(ctx)` | Get comment-to-DM link tracking |
| `client.CommentAutomationsAPI.UpdateCommentAutomation(ctx)` | Update automation settings |
| `client.CommentAutomationsAPI.UpdateCommentLinkTracking(ctx)` | Turn comment-to-DM link tracking on or off |
| `client.CommentAutomationsAPI.DeleteCommentAutomation(ctx)` | Delete automation |

### Comments (Inbox)
| Method | Description |
|--------|-------------|
| `client.CommentsAPI.ListInboxComments(ctx)` | List commented posts |
| `client.CommentsAPI.GetInboxPostComments(ctx)` | Get post comments |
| `client.CommentsAPI.DeleteInboxComment(ctx)` | Delete comment |
| `client.CommentsAPI.EditInboxComment(ctx)` | Edit comment |
| `client.CommentsAPI.HideInboxComment(ctx)` | Hide comment |
| `client.CommentsAPI.LikeInboxComment(ctx)` | Like comment |
| `client.CommentsAPI.LikePost(ctx)` | Like post |
| `client.CommentsAPI.PinInboxComment(ctx)` | Pin comment |
| `client.CommentsAPI.ReplyToInboxPost(ctx)` | Reply to comment |
| `client.CommentsAPI.SendPrivateReplyToComment(ctx)` | Send private reply |
| `client.CommentsAPI.SetCommentModeration(ctx)` | Set comment moderation status |
| `client.CommentsAPI.UnhideInboxComment(ctx)` | Unhide comment |
| `client.CommentsAPI.UnlikeInboxComment(ctx)` | Unlike comment |
| `client.CommentsAPI.UnlikePost(ctx)` | Unlike post |
| `client.CommentsAPI.UnpinInboxComment(ctx)` | Unpin comment |

### Commerce
| Method | Description |
|--------|-------------|
| `client.CommerceAPI.ListCommerceCatalogSyncs(ctx)` | List catalog syncs |
| `client.CommerceAPI.ListCommerceChannels(ctx)` | List sales channels |
| `client.CommerceAPI.ListCommerceCollectionMetafields(ctx)` | List collection metafields |
| `client.CommerceAPI.ListCommerceCollections(ctx)` | List collections |
| `client.CommerceAPI.ListCommerceCustomers(ctx)` | List customers |
| `client.CommerceAPI.ListCommerceDiscounts(ctx)` | List discounts |
| `client.CommerceAPI.ListCommerceInventory(ctx)` | Get a product's stock |
| `client.CommerceAPI.ListCommerceLocations(ctx)` | List locations |
| `client.CommerceAPI.ListCommerceMarkets(ctx)` | List markets |
| `client.CommerceAPI.ListCommerceMenus(ctx)` | List navigation menus |
| `client.CommerceAPI.ListCommerceMetaobjectDefinitions(ctx)` | List metaobject definitions |
| `client.CommerceAPI.ListCommerceMetaobjects(ctx)` | List metaobjects of a type |
| `client.CommerceAPI.ListCommerceOrders(ctx)` | List orders |
| `client.CommerceAPI.ListCommercePages(ctx)` | List pages |
| `client.CommerceAPI.ListCommercePriceLists(ctx)` | List price lists |
| `client.CommerceAPI.ListCommerceProductMetafields(ctx)` | List product metafields |
| `client.CommerceAPI.ListCommerceProducts(ctx)` | List products |
| `client.CommerceAPI.ListCommerceRedirects(ctx)` | List URL redirects |
| `client.CommerceAPI.CreateCommerceCatalogSync(ctx)` | Sync a store into a Meta catalog |
| `client.CommerceAPI.CreateCommerceCollection(ctx)` | Create a collection |
| `client.CommerceAPI.CreateCommerceDiscount(ctx)` | Create a discount |
| `client.CommerceAPI.CreateCommerceDraftOrder(ctx)` | Create a draft order |
| `client.CommerceAPI.CreateCommerceMenu(ctx)` | Create a navigation menu |
| `client.CommerceAPI.CreateCommerceMetaobject(ctx)` | Create a metaobject |
| `client.CommerceAPI.CreateCommerceOrderEdit(ctx)` | Edit an order |
| `client.CommerceAPI.CreateCommercePage(ctx)` | Create a page |
| `client.CommerceAPI.CreateCommerceProduct(ctx)` | Create a product |
| `client.CommerceAPI.CreateCommerceProductOptions(ctx)` | Add options |
| `client.CommerceAPI.CreateCommerceProductVariants(ctx)` | Add variants |
| `client.CommerceAPI.CreateCommerceRedirect(ctx)` | Create a URL redirect |
| `client.CommerceAPI.CreateCommerceRefund(ctx)` | Refund an order |
| `client.CommerceAPI.GetCommerceCatalogSync(ctx)` | Get a catalog sync |
| `client.CommerceAPI.GetCommerceCollection(ctx)` | Get a collection |
| `client.CommerceAPI.GetCommerceCustomer(ctx)` | Get a customer |
| `client.CommerceAPI.GetCommerceDiscount(ctx)` | Get a discount |
| `client.CommerceAPI.GetCommerceDraftOrder(ctx)` | Get a draft order |
| `client.CommerceAPI.GetCommerceMenu(ctx)` | Get a navigation menu |
| `client.CommerceAPI.GetCommerceMetaobject(ctx)` | Get a metaobject |
| `client.CommerceAPI.GetCommerceOrder(ctx)` | Get an order |
| `client.CommerceAPI.GetCommercePage(ctx)` | Get a page |
| `client.CommerceAPI.GetCommerceProduct(ctx)` | Get a product |
| `client.CommerceAPI.GetCommerceStore(ctx)` | Get a store |
| `client.CommerceAPI.UpdateCommerceCollection(ctx)` | Update a collection |
| `client.CommerceAPI.UpdateCommerceDiscount(ctx)` | Update a discount |
| `client.CommerceAPI.UpdateCommerceMenu(ctx)` | Replace a navigation menu |
| `client.CommerceAPI.UpdateCommerceMetaobject(ctx)` | Update a metaobject |
| `client.CommerceAPI.UpdateCommerceOrder(ctx)` | Update an order's shipping address |
| `client.CommerceAPI.UpdateCommercePage(ctx)` | Update a page |
| `client.CommerceAPI.UpdateCommerceProduct(ctx)` | Update a product |
| `client.CommerceAPI.UpdateCommerceProductPrices(ctx)` | Update variant prices |
| `client.CommerceAPI.UpdateCommerceRedirect(ctx)` | Update a URL redirect |
| `client.CommerceAPI.DeleteCommerceCatalogSync(ctx)` | Stop a catalog sync |
| `client.CommerceAPI.DeleteCommerceCollection(ctx)` | Delete a collection |
| `client.CommerceAPI.DeleteCommerceCollectionMetafields(ctx)` | Delete collection metafields |
| `client.CommerceAPI.DeleteCommerceDiscount(ctx)` | Delete a discount |
| `client.CommerceAPI.DeleteCommerceMarketingActivity(ctx)` | Delete a marketing activity |
| `client.CommerceAPI.DeleteCommerceMenu(ctx)` | Delete a navigation menu |
| `client.CommerceAPI.DeleteCommerceMetaobject(ctx)` | Delete a metaobject |
| `client.CommerceAPI.DeleteCommercePage(ctx)` | Delete a page |
| `client.CommerceAPI.DeleteCommercePriceListPrices(ctx)` | Remove fixed prices |
| `client.CommerceAPI.DeleteCommerceProductMetafields(ctx)` | Delete product metafields |
| `client.CommerceAPI.DeleteCommerceProductOptions(ctx)` | Delete options |
| `client.CommerceAPI.DeleteCommerceProductVariants(ctx)` | Delete variants |
| `client.CommerceAPI.DeleteCommerceRedirect(ctx)` | Delete a URL redirect |
| `client.CommerceAPI.AddCommerceDiscountCodes(ctx)` | Add codes to a discount |
| `client.CommerceAPI.AddCommerceMarketingEngagement(ctx)` | Report daily engagement |
| `client.CommerceAPI.AddCommerceProductImages(ctx)` | Add images |
| `client.CommerceAPI.CancelCommerceOrder(ctx)` | Cancel an order |
| `client.CommerceAPI.ChangeCommerceCollectionChannels(ctx)` | Publish or unpublish a collection |
| `client.CommerceAPI.ChangeCommerceCollectionProducts(ctx)` | Add or remove products in a collection |
| `client.CommerceAPI.ChangeCommerceInventory(ctx)` | Set or adjust stock |
| `client.CommerceAPI.ChangeCommerceProductChannels(ctx)` | Publish or unpublish a product |
| `client.CommerceAPI.ChangeCommerceProductState(ctx)` | Activate, deactivate, archive or delete products |
| `client.CommerceAPI.ChangeCommerceProductTags(ctx)` | Add or remove tags in bulk |
| `client.CommerceAPI.DuplicateCommerceProduct(ctx)` | Duplicate a product |
| `client.CommerceAPI.RemoveCommerceProductImages(ctx)` | Remove images |
| `client.CommerceAPI.ReorderCommerceCollectionProducts(ctx)` | Reorder products in a collection |
| `client.CommerceAPI.ReorderCommerceProductImages(ctx)` | Reorder images |
| `client.CommerceAPI.RunCommerceCatalogSync(ctx)` | Run a catalog sync now |
| `client.CommerceAPI.SendCommerceDraftOrderInvoice(ctx)` | Send a draft order invoice |
| `client.CommerceAPI.SetCommerceCollectionMetafields(ctx)` | Set collection metafields |
| `client.CommerceAPI.SetCommerceDiscountActive(ctx)` | Activate or deactivate a discount |
| `client.CommerceAPI.SetCommercePriceListPrices(ctx)` | Set fixed prices |
| `client.CommerceAPI.SetCommerceProductMetafields(ctx)` | Set product metafields |
| `client.CommerceAPI.UpsertCommerceMarketingActivity(ctx)` | Record a marketing activity |

### Connected Apps
| Method | Description |
|--------|-------------|
| `client.ConnectedAppsAPI.ListConnectedApps(ctx)` | List connected apps |
| `client.ConnectedAppsAPI.RevokeConnectedApp(ctx)` | Revoke connected app |

### Contacts
| Method | Description |
|--------|-------------|
| `client.ContactsAPI.ListContactGroups(ctx)` | List contact groups |
| `client.ContactsAPI.ListContacts(ctx)` | List contacts |
| `client.ContactsAPI.BulkCreateContacts(ctx)` | Bulk create contacts |
| `client.ContactsAPI.CreateContact(ctx)` | Create contact |
| `client.ContactsAPI.GetContact(ctx)` | Get contact |
| `client.ContactsAPI.GetContactChannels(ctx)` | List channels for a contact |
| `client.ContactsAPI.UpdateContact(ctx)` | Update contact |
| `client.ContactsAPI.DeleteContact(ctx)` | Delete contact |
| `client.ContactsAPI.AutocompleteContacts(ctx)` | Search people |

### Content Retention
| Method | Description |
|--------|-------------|
| `client.ContentRetentionAPI.GetContentRetention(ctx)` | Get content retention mode |
| `client.ContentRetentionAPI.UpdateContentRetention(ctx)` | Turn zero content retention on or off |

### Conversion Audit
| Method | Description |
|--------|-------------|
| `client.ConversionAuditAPI.ListConversionAuditMonitors(ctx)` | List watched domains |
| `client.ConversionAuditAPI.CreateConversionAuditMonitor(ctx)` | Watch a domain |
| `client.ConversionAuditAPI.GetLatestConversionAudit(ctx)` | Get a host's latest stored conversion audit |
| `client.ConversionAuditAPI.GetMetaConversionAudit(ctx)` | Audit a connected Meta pixel from inside Events Manager |
| `client.ConversionAuditAPI.DeleteConversionAuditMonitor(ctx)` | Stop watching a domain |
| `client.ConversionAuditAPI.AuditConversionTracking(ctx)` | Audit a site's ad conversion tracking |

### Conversions
| Method | Description |
|--------|-------------|
| `client.ConversionsAPI.ListAdConversionAssociations(ctx)` | List associated campaigns |
| `client.ConversionsAPI.ListAdConversionDestinations(ctx)` | List conversion destinations |
| `client.ConversionsAPI.ListAdConversionGoals(ctx)` | List account conversion goals |
| `client.ConversionsAPI.ListAdCustomConversions(ctx)` | List custom conversions |
| `client.ConversionsAPI.ListConversionActions(ctx)` | List conversion actions |
| `client.ConversionsAPI.ListConversionAssociations(ctx)` | List associated campaigns |
| `client.ConversionsAPI.ListConversionDestinations(ctx)` | List conversion destinations |
| `client.ConversionsAPI.ListCustomConversionGoals(ctx)` | List custom conversion goals |
| `client.ConversionsAPI.ListEventDestinations(ctx)` | List event destinations |
| `client.ConversionsAPI.ListEventNames(ctx)` | List stored event names |
| `client.ConversionsAPI.ListEvents(ctx)` | List stored events |
| `client.ConversionsAPI.ListForwardingRules(ctx)` | List forwarding rules |
| `client.ConversionsAPI.ListTagManagerContainers(ctx)` | List Google Tag Manager containers |
| `client.ConversionsAPI.ListTrackingSiteAdAccounts(ctx)` | List a profile's ad accounts that can receive conversions |
| `client.ConversionsAPI.ListTrackingSiteAdClicks(ctx)` | List a tracking site's ad clicks by platform |
| `client.ConversionsAPI.ListTrackingSiteRecentHits(ctx)` | List a tracking site's latest hits |
| `client.ConversionsAPI.ListTrackingSiteSeenEvents(ctx)` | List unmapped events seen on a tracking site |
| `client.ConversionsAPI.ListTrackingSites(ctx)` | List tracking sites |
| `client.ConversionsAPI.CreateAdConversionDestination(ctx)` | Create a conversion destination |
| `client.ConversionsAPI.CreateAdCustomConversion(ctx)` | Create custom conversion |
| `client.ConversionsAPI.CreateConversionAction(ctx)` | Create conversion action |
| `client.ConversionsAPI.CreateConversionDestination(ctx)` | Create a conversion destination |
| `client.ConversionsAPI.CreateCustomConversionGoal(ctx)` | Create a custom conversion goal |
| `client.ConversionsAPI.CreateEventDestination(ctx)` | Add an event destination |
| `client.ConversionsAPI.CreateFacebookDataset(ctx)` | Get the Page dataset for Messenger events |
| `client.ConversionsAPI.CreateForwardingRule(ctx)` | Add a forwarding rule |
| `client.ConversionsAPI.CreateTrackingSite(ctx)` | Turn on server-side tracking for a website |
| `client.ConversionsAPI.GetAdConversionDestination(ctx)` | Get a conversion destination |
| `client.ConversionsAPI.GetAdConversionMetrics(ctx)` | Get attribution metrics |
| `client.ConversionsAPI.GetConversionDestination(ctx)` | Get a conversion destination |
| `client.ConversionsAPI.GetConversionMetrics(ctx)` | Get attribution metrics |
| `client.ConversionsAPI.GetConversionPaths(ctx)` | List the touch paths that lead to conversions |
| `client.ConversionsAPI.GetConversionsQuality(ctx)` | Get Event Match Quality |
| `client.ConversionsAPI.GetEvent(ctx)` | Get one stored event and its deliveries |
| `client.ConversionsAPI.GetEventsAccuracy(ctx)` | Get delivery accuracy per destination |
| `client.ConversionsAPI.GetEventsOverview(ctx)` | Get today's tracking overview |
| `client.ConversionsAPI.GetEventsOverviewDaily(ctx)` | Get daily tracking figures |
| `client.ConversionsAPI.GetLtvCohorts(ctx)` | Get buyer cohorts by first purchase month and first channel |
| `client.ConversionsAPI.GetSurveyAnswers(ctx)` | Get post-purchase survey answers |
| `client.ConversionsAPI.GetTrackingSite(ctx)` | Get a tracking site |
| `client.ConversionsAPI.GetTrackingSiteDnsSetup(ctx)` | Get a one-click DNS setup link for a tracking site |
| `client.ConversionsAPI.UpdateAdConversionDestination(ctx)` | Update a conversion destination |
| `client.ConversionsAPI.UpdateAdConversionGoals(ctx)` | Update account conversion goals |
| `client.ConversionsAPI.UpdateConversionAction(ctx)` | Update a conversion action's settings |
| `client.ConversionsAPI.UpdateConversionDestination(ctx)` | Update a conversion destination |
| `client.ConversionsAPI.UpdateCustomConversionGoal(ctx)` | Update a custom conversion goal |
| `client.ConversionsAPI.UpdateForwardingRule(ctx)` | Update a forwarding rule |
| `client.ConversionsAPI.UpdateTrackingSite(ctx)` | Update a tracking site |
| `client.ConversionsAPI.DeleteAdConversionDestination(ctx)` | Delete a conversion destination |
| `client.ConversionsAPI.DeleteConversionDestination(ctx)` | Delete a conversion destination |
| `client.ConversionsAPI.DeleteEventDestination(ctx)` | Remove an event destination |
| `client.ConversionsAPI.DeleteForwardingRule(ctx)` | Remove a forwarding rule |
| `client.ConversionsAPI.DeleteTrackingSite(ctx)` | Delete a tracking site |
| `client.ConversionsAPI.AddAdConversionAssociations(ctx)` | Associate campaigns |
| `client.ConversionsAPI.AddConversionAssociations(ctx)` | Associate campaigns |
| `client.ConversionsAPI.AdjustConversions(ctx)` | Adjust uploaded conversions |
| `client.ConversionsAPI.CheckTrackingSiteHostname(ctx)` | Check a tracking site's custom subdomain now |
| `client.ConversionsAPI.CheckTrackingSiteProxy(ctx)` | Check a tracking site's own-domain path |
| `client.ConversionsAPI.CheckTrackingSiteTag(ctx)` | Check the tag on a tracking site's homepage |
| `client.ConversionsAPI.InstallTrackingSiteWithTagManager(ctx)` | Install a tracking site's tag through Google Tag Manager |
| `client.ConversionsAPI.LinkTrackingSiteAdAccount(ctx)` | Send a profile's conversions to an ad account |
| `client.ConversionsAPI.RemoveAdConversionAssociations(ctx)` | Remove associated campaigns |
| `client.ConversionsAPI.RemoveConversionAssociations(ctx)` | Remove associated campaigns |
| `client.ConversionsAPI.RemoveCustomConversionGoal(ctx)` | Remove a custom conversion goal |
| `client.ConversionsAPI.RestateEvent(ctx)` | Change a stored event's value |
| `client.ConversionsAPI.RetractEvent(ctx)` | Retract a stored event |
| `client.ConversionsAPI.RetryTrackingSiteInstall(ctx)` | Retry a tracking site's tag install |
| `client.ConversionsAPI.RotateTrackingSiteKey(ctx)` | Rotate a tracking site's key |
| `client.ConversionsAPI.SendConversions(ctx)` | Send conversion events to one destination (legacy) |
| `client.ConversionsAPI.SendEvents(ctx)` | Send events to every destination |
| `client.ConversionsAPI.SendTrackingSiteInstallEmail(ctx)` | Email a tracking site's install line |
| `client.ConversionsAPI.TestCustomEndpoint(ctx)` | Send a test event to a custom endpoint |

### Creator Campaigns
| Method | Description |
|--------|-------------|
| `client.CreatorCampaignsAPI.ListCampaignDrafts(ctx)` | List campaign drafts |
| `client.CreatorCampaignsAPI.ListCampaignLedger(ctx)` | List campaign ledger |
| `client.CreatorCampaignsAPI.ListCampaignOrders(ctx)` | List campaign orders |
| `client.CreatorCampaignsAPI.ListCampaignParticipants(ctx)` | List campaign participants |
| `client.CreatorCampaignsAPI.ListCampaignPayables(ctx)` | List campaign payables |
| `client.CreatorCampaignsAPI.ListCampaignPayoutBatches(ctx)` | List payout batches |
| `client.CreatorCampaignsAPI.ListCampaignSamples(ctx)` | List campaign sample requests |
| `client.CreatorCampaignsAPI.ListCampaignSubmissions(ctx)` | List campaign submissions |
| `client.CreatorCampaignsAPI.ListCreatorCampaigns(ctx)` | List creator campaigns |
| `client.CreatorCampaignsAPI.CreateCampaignAdjustment(ctx)` | Create campaign adjustment |
| `client.CreatorCampaignsAPI.CreateCampaignInviteLink(ctx)` | Create campaign invite link |
| `client.CreatorCampaignsAPI.CreateCampaignParticipant(ctx)` | Invite campaign participant |
| `client.CreatorCampaignsAPI.CreateCampaignPayoutBatch(ctx)` | Pay creators with one card payment |
| `client.CreatorCampaignsAPI.CreateCreatorCampaign(ctx)` | Create creator campaign |
| `client.CreatorCampaignsAPI.GetCampaignAdResults(ctx)` | Get campaign ad results |
| `client.CreatorCampaignsAPI.GetCampaignDraft(ctx)` | Get campaign draft |
| `client.CreatorCampaignsAPI.GetCampaignParticipant(ctx)` | Get campaign participant |
| `client.CreatorCampaignsAPI.GetCampaignReport(ctx)` | Get campaign report |
| `client.CreatorCampaignsAPI.GetCampaignSubmission(ctx)` | Get campaign submission |
| `client.CreatorCampaignsAPI.GetCreatorCampaign(ctx)` | Get creator campaign |
| `client.CreatorCampaignsAPI.UpdateCreatorCampaign(ctx)` | Update creator campaign |
| `client.CreatorCampaignsAPI.ActivateCreatorCampaign(ctx)` | Activate creator campaign |
| `client.CreatorCampaignsAPI.ApproveCampaignDraft(ctx)` | Approve campaign draft |
| `client.CreatorCampaignsAPI.ApproveCampaignParticipant(ctx)` | Approve pending campaign participant |
| `client.CreatorCampaignsAPI.ApproveCampaignSample(ctx)` | Approve campaign sample request |
| `client.CreatorCampaignsAPI.ApproveCampaignSubmission(ctx)` | Approve campaign submission |
| `client.CreatorCampaignsAPI.CloseCreatorCampaign(ctx)` | Close creator campaign |
| `client.CreatorCampaignsAPI.DeclineCampaignSample(ctx)` | Decline campaign sample request |
| `client.CreatorCampaignsAPI.DenyCampaignParticipant(ctx)` | Deny pending campaign participant |
| `client.CreatorCampaignsAPI.LaunchCampaignAds(ctx)` | Launch campaign posts as ads |
| `client.CreatorCampaignsAPI.MoveCampaignParticipant(ctx)` | Move participant to another campaign |
| `client.CreatorCampaignsAPI.PauseCreatorCampaign(ctx)` | Pause creator campaign |
| `client.CreatorCampaignsAPI.PreviewCampaignPayoutBatch(ctx)` | Preview a payout batch |
| `client.CreatorCampaignsAPI.RaiseCreatorCampaignBudget(ctx)` | Raise creator campaign budget |
| `client.CreatorCampaignsAPI.ReinstateCampaignParticipant(ctx)` | Reinstate campaign participant |
| `client.CreatorCampaignsAPI.RejectCampaignDraft(ctx)` | Reject campaign draft |
| `client.CreatorCampaignsAPI.RejectCampaignSubmission(ctx)` | Reject campaign submission |
| `client.CreatorCampaignsAPI.RemoveCampaignParticipant(ctx)` | Remove campaign participant |
| `client.CreatorCampaignsAPI.ReopenCampaignSubmission(ctx)` | Reopen campaign submission |
| `client.CreatorCampaignsAPI.RequestCampaignDraftRevision(ctx)` | Request changes on a campaign draft |
| `client.CreatorCampaignsAPI.ResendCampaignParticipantInvite(ctx)` | Resend campaign participant invite |
| `client.CreatorCampaignsAPI.SettleCampaignParticipant(ctx)` | Settle campaign participant |
| `client.CreatorCampaignsAPI.ShipCampaignSample(ctx)` | Mark campaign sample shipped |
| `client.CreatorCampaignsAPI.SuspendCampaignParticipant(ctx)` | Suspend campaign participant |

### Creator Portal
| Method | Description |
|--------|-------------|
| `client.CreatorPortalAPI.CreateCreatorPayoutLogin(ctx)` | Open the creator's Stripe dashboard |
| `client.CreatorPortalAPI.GetCreatorPayoutStatement(ctx)` | Download a payout statement |
| `client.CreatorPortalAPI.GetCreatorPayouts(ctx)` | List a creator's earnings history |
| `client.CreatorPortalAPI.GetCreatorPortal(ctx)` | Read a creator invite or participant page |
| `client.CreatorPortalAPI.JoinCreatorCampaign(ctx)` | Join a campaign |
| `client.CreatorPortalAPI.PresignCreatorDraftUpload(ctx)` | Get an upload URL for a draft |
| `client.CreatorPortalAPI.RecoverCreatorPortalLinks(ctx)` | Email a creator their campaign links |
| `client.CreatorPortalAPI.RemoveCreatorAccount(ctx)` | Remove a connected account |
| `client.CreatorPortalAPI.RequestCreatorSample(ctx)` | Request a product sample |
| `client.CreatorPortalAPI.SetCreatorSparkCode(ctx)` | Set a post's Spark code |
| `client.CreatorPortalAPI.StartCreatorConnect(ctx)` | Start connecting a creator account |
| `client.CreatorPortalAPI.StartCreatorPayouts(ctx)` | Start payout onboarding |
| `client.CreatorPortalAPI.SubmitCreatorDraft(ctx)` | Submit a draft for review |
| `client.CreatorPortalAPI.SubmitCreatorPost(ctx)` | Submit a post |

### Custom Fields
| Method | Description |
|--------|-------------|
| `client.CustomFieldsAPI.ListCustomFields(ctx)` | List custom field definitions |
| `client.CustomFieldsAPI.CreateCustomField(ctx)` | Create custom field |
| `client.CustomFieldsAPI.UpdateCustomField(ctx)` | Update custom field |
| `client.CustomFieldsAPI.DeleteCustomField(ctx)` | Delete custom field |
| `client.CustomFieldsAPI.ClearContactFieldValue(ctx)` | Clear custom field value |
| `client.CustomFieldsAPI.SetContactFieldValue(ctx)` | Set custom field value |

### Discord
| Method | Description |
|--------|-------------|
| `client.DiscordAPI.ListDiscordGuildMembers(ctx)` | List Discord guild members |
| `client.DiscordAPI.ListDiscordGuildRoles(ctx)` | List Discord guild roles |
| `client.DiscordAPI.ListDiscordPinnedMessages(ctx)` | List pinned messages |
| `client.DiscordAPI.ListDiscordScheduledEvents(ctx)` | List Discord scheduled events |
| `client.DiscordAPI.CreateDiscordGuildRole(ctx)` | Create a Discord guild role |
| `client.DiscordAPI.CreateDiscordScheduledEvent(ctx)` | Create a Discord scheduled event |
| `client.DiscordAPI.CreateDiscordThread(ctx)` | Create a Discord public thread |
| `client.DiscordAPI.GetDiscordChannels(ctx)` | List Discord guild channels |
| `client.DiscordAPI.GetDiscordGuildMember(ctx)` | Get a Discord guild member |
| `client.DiscordAPI.GetDiscordScheduledEvent(ctx)` | Get a Discord scheduled event |
| `client.DiscordAPI.GetDiscordSettings(ctx)` | Get Discord account settings |
| `client.DiscordAPI.UpdateDiscordScheduledEvent(ctx)` | Update a Discord scheduled event |
| `client.DiscordAPI.UpdateDiscordSettings(ctx)` | Update Discord settings |
| `client.DiscordAPI.DeleteDiscordGuildRole(ctx)` | Delete a Discord guild role |
| `client.DiscordAPI.DeleteDiscordMessage(ctx)` | Delete a Discord channel message |
| `client.DiscordAPI.DeleteDiscordScheduledEvent(ctx)` | Delete a Discord scheduled event |
| `client.DiscordAPI.AddDiscordMemberRole(ctx)` | Assign a role to a guild member |
| `client.DiscordAPI.CrosspostDiscordMessage(ctx)` | Crosspost Discord message |
| `client.DiscordAPI.EditDiscordGuildRole(ctx)` | Edit a Discord guild role |
| `client.DiscordAPI.PinDiscordMessage(ctx)` | Pin a Discord message |
| `client.DiscordAPI.RemoveDiscordMemberRole(ctx)` | Remove a role from a guild member |
| `client.DiscordAPI.SearchDiscordGuildMembers(ctx)` | Search Discord guild members |
| `client.DiscordAPI.SendDiscordDirectMessage(ctx)` | Send a Discord Direct Message |
| `client.DiscordAPI.UnpinDiscordMessage(ctx)` | Unpin a Discord message |

### Email
| Method | Description |
|--------|-------------|
| `client.EmailAPI.ListEmailDrafts(ctx)` | List drafts |
| `client.EmailAPI.ListEmailFolders(ctx)` | List mailbox folders |
| `client.EmailAPI.ListEmailLabels(ctx)` | List labels |
| `client.EmailAPI.ListEmailMessages(ctx)` | List email messages |
| `client.EmailAPI.ListEmailSendAs(ctx)` | List send-as addresses |
| `client.EmailAPI.ListEmailSharedMailboxes(ctx)` | List shared mailboxes |
| `client.EmailAPI.ListEmailSignatures(ctx)` | List signatures |
| `client.EmailAPI.ListEmailThreads(ctx)` | List email threads |
| `client.EmailAPI.ListScheduledEmails(ctx)` | List scheduled emails |
| `client.EmailAPI.CreateEmailDraft(ctx)` | Create a draft |
| `client.EmailAPI.CreateEmailLabel(ctx)` | Create a label |
| `client.EmailAPI.CreateEmailSignature(ctx)` | Create a signature |
| `client.EmailAPI.CreateImapAccount(ctx)` | Connect an IMAP mailbox |
| `client.EmailAPI.GetEmailDraft(ctx)` | Get a draft |
| `client.EmailAPI.GetEmailMessage(ctx)` | Get an email message |
| `client.EmailAPI.GetEmailSignature(ctx)` | Get a signature |
| `client.EmailAPI.GetEmailThread(ctx)` | Get an email thread with its messages |
| `client.EmailAPI.GetScheduledEmail(ctx)` | Get a scheduled email |
| `client.EmailAPI.UpdateEmailDraft(ctx)` | Update a draft |
| `client.EmailAPI.UpdateEmailMessage(ctx)` | Mark read or starred, label, or move a message |
| `client.EmailAPI.UpdateEmailSignature(ctx)` | Update a signature |
| `client.EmailAPI.UpdateEmailThread(ctx)` | Update every message in a thread |
| `client.EmailAPI.DeleteEmailDraft(ctx)` | Delete a draft |
| `client.EmailAPI.DeleteEmailLabel(ctx)` | Delete a label |
| `client.EmailAPI.DeleteEmailSendAs(ctx)` | Remove a declared send-as address |
| `client.EmailAPI.DeleteEmailSignature(ctx)` | Delete a signature |
| `client.EmailAPI.AddEmailSharedMailbox(ctx)` | Add a shared mailbox |
| `client.EmailAPI.CancelScheduledEmail(ctx)` | Cancel a scheduled email |
| `client.EmailAPI.DeclareEmailSendAs(ctx)` | Declare a send-as address |
| `client.EmailAPI.DiscoverImapSettings(ctx)` | Find the mail settings for an address |
| `client.EmailAPI.DownloadEmailAttachment(ctx)` | Download an attachment |
| `client.EmailAPI.ForwardEmailMessage(ctx)` | Forward a message |
| `client.EmailAPI.ImportEmailSignatures(ctx)` | Import Gmail signatures |
| `client.EmailAPI.ReplyEmailMessage(ctx)` | Reply to a message |
| `client.EmailAPI.SendEmailDraft(ctx)` | Send a draft |
| `client.EmailAPI.SendEmailMessage(ctx)` | Send an email |
| `client.EmailAPI.TrashEmailMessage(ctx)` | Move a message to trash |

### Feedback
| Method | Description |
|--------|-------------|
| `client.FeedbackAPI.SubmitFeedback(ctx)` | Submit feedback |

### Files
| Method | Description |
|--------|-------------|
| `client.FilesAPI.ListFiles(ctx)` | List files in a folder or search the drive |
| `client.FilesAPI.CreateFilePickerSession(ctx)` | Create a hosted Google Picker session |
| `client.FilesAPI.CreateFolder(ctx)` | Create a folder |
| `client.FilesAPI.GetFile(ctx)` | Get a file or folder |
| `client.FilesAPI.GetFileShareLink(ctx)` | Get an anyone-with-the-link share link |
| `client.FilesAPI.UpdateFile(ctx)` | Rename or move a file |
| `client.FilesAPI.DownloadFile(ctx)` | Download a file |
| `client.FilesAPI.TrashFile(ctx)` | Move a file to the trash |
| `client.FilesAPI.UploadFile(ctx)` | Upload a file |

### GMB Attributes
| Method | Description |
|--------|-------------|
| `client.GMBAttributesAPI.GetGmbAttributeMetadata(ctx)` | Get attribute metadata |
| `client.GMBAttributesAPI.GetGoogleBusinessAttributes(ctx)` | Get attributes |
| `client.GMBAttributesAPI.UpdateGoogleBusinessAttributes(ctx)` | Update attributes |

### GMB Food Menus
| Method | Description |
|--------|-------------|
| `client.GMBFoodMenusAPI.GetGoogleBusinessFoodMenus(ctx)` | Get food menus |
| `client.GMBFoodMenusAPI.UpdateGoogleBusinessFoodMenus(ctx)` | Update food menus |

### GMB Location Details
| Method | Description |
|--------|-------------|
| `client.GMBLocationDetailsAPI.GetGoogleBusinessLocationDetails(ctx)` | Get location details |
| `client.GMBLocationDetailsAPI.UpdateGoogleBusinessLocationDetails(ctx)` | Update location details |

### GMB Media
| Method | Description |
|--------|-------------|
| `client.GMBMediaAPI.ListGoogleBusinessMedia(ctx)` | List media |
| `client.GMBMediaAPI.CreateGoogleBusinessMedia(ctx)` | Upload photo |
| `client.GMBMediaAPI.DeleteGoogleBusinessMedia(ctx)` | Delete photo |

### GMB Place Actions
| Method | Description |
|--------|-------------|
| `client.GMBPlaceActionsAPI.ListGoogleBusinessPlaceActions(ctx)` | List action links |
| `client.GMBPlaceActionsAPI.CreateGoogleBusinessPlaceAction(ctx)` | Create action link |
| `client.GMBPlaceActionsAPI.UpdateGoogleBusinessPlaceAction(ctx)` | Update action link |
| `client.GMBPlaceActionsAPI.DeleteGoogleBusinessPlaceAction(ctx)` | Delete action link |

### GMB Services
| Method | Description |
|--------|-------------|
| `client.GMBServicesAPI.GetGoogleBusinessServices(ctx)` | Get services |
| `client.GMBServicesAPI.UpdateGoogleBusinessServices(ctx)` | Replace services |

### GMB Verifications
| Method | Description |
|--------|-------------|
| `client.GMBVerificationsAPI.GetGoogleBusinessVerifications(ctx)` | Get verification state |
| `client.GMBVerificationsAPI.CompleteGoogleBusinessVerification(ctx)` | Complete a verification |
| `client.GMBVerificationsAPI.FetchGoogleBusinessVerificationOptions(ctx)` | Fetch verification options |
| `client.GMBVerificationsAPI.StartGoogleBusinessVerification(ctx)` | Start a verification |

### Inbox Analytics
| Method | Description |
|--------|-------------|
| `client.InboxAnalyticsAPI.ListInboxConversationAnalytics(ctx)` | List conversation analytics |
| `client.InboxAnalyticsAPI.GetInboxConversationAnalytics(ctx)` | Get conversation analytics |
| `client.InboxAnalyticsAPI.GetInboxHeatmap(ctx)` | Get day × hour heatmap |
| `client.InboxAnalyticsAPI.GetInboxResponseTime(ctx)` | Get inbox response-time stats |
| `client.InboxAnalyticsAPI.GetInboxSourceBreakdown(ctx)` | Get inbox source breakdown |
| `client.InboxAnalyticsAPI.GetInboxTopAccounts(ctx)` | Get top accounts by inbox volume |
| `client.InboxAnalyticsAPI.GetInboxVolume(ctx)` | Get inbox messaging volume |

### Instagram
| Method | Description |
|--------|-------------|
| `client.InstagramAPI.ListInstagramCollaborationInvites(ctx)` | List the collaboration invites an Instagram account received |
| `client.InstagramAPI.ListInstagramLiveMedia(ctx)` | List the live broadcasts of an Instagram account |
| `client.InstagramAPI.ListInstagramMediaCollaborators(ctx)` | List the collaborators of an Instagram post |
| `client.InstagramAPI.ListInstagramStories(ctx)` | List active Instagram stories |
| `client.InstagramAPI.ListInstagramTaggedMedia(ctx)` | List the posts an Instagram account is tagged in |
| `client.InstagramAPI.GetInstagramAudio(ctx)` | Get Instagram audio metadata |
| `client.InstagramAPI.GetInstagramBusinessDiscovery(ctx)` | Look up a public Instagram Business account |
| `client.InstagramAPI.GetInstagramMentionedComment(ctx)` | Get a comment that mentions an Instagram account |
| `client.InstagramAPI.GetInstagramMentionedMedia(ctx)` | Get a post that mentions an Instagram account in its caption |
| `client.InstagramAPI.GetInstagramPublishingLimit(ctx)` | Get Instagram publishing limit |
| `client.InstagramAPI.GetInstagramStoryInsights(ctx)` | Get Instagram story insights |
| `client.InstagramAPI.RespondToInstagramCollaborationInvite(ctx)` | Accept or decline an Instagram collaboration invite |
| `client.InstagramAPI.SearchInstagramAudio(ctx)` | Search Instagram audio |
| `client.InstagramAPI.SearchInstagramHashtag(ctx)` | Search public Instagram media by hashtag |

### Lead Gen
| Method | Description |
|--------|-------------|
| `client.LeadGenAPI.ListFormLeads(ctx)` | List leads for a single form |
| `client.LeadGenAPI.ListLeadForms(ctx)` | List lead forms |
| `client.LeadGenAPI.ListLeads(ctx)` | List submitted leads |
| `client.LeadGenAPI.CreateLead(ctx)` | Create a lead from your own form |
| `client.LeadGenAPI.CreateLeadForm(ctx)` | Create a lead form |
| `client.LeadGenAPI.CreateTestLead(ctx)` | Create a test lead |
| `client.LeadGenAPI.GetLeadForm(ctx)` | Get a lead form |
| `client.LeadGenAPI.UpdateLead(ctx)` | Update a lead's status |
| `client.LeadGenAPI.DeleteLead(ctx)` | Delete a Meta lead |
| `client.LeadGenAPI.DeleteTestLead(ctx)` | Delete a test lead |
| `client.LeadGenAPI.ArchiveLeadForm(ctx)` | Archive a lead form |
| `client.LeadGenAPI.CountLeads(ctx)` | Count leads by status |

### Ledger
| Method | Description |
|--------|-------------|
| `client.LedgerAPI.ListLedgerEntries(ctx)` | List ledger entries |
| `client.LedgerAPI.GetLedgerBalances(ctx)` | Get ledger balances |

### Mentions
| Method | Description |
|--------|-------------|
| `client.MentionsAPI.ListInboxMentions(ctx)` | List mentions |
| `client.MentionsAPI.ReplyToMention(ctx)` | Reply to a mention |

### Messages (Inbox)
| Method | Description |
|--------|-------------|
| `client.MessagesAPI.ListConversationLabels(ctx)` | List the labels on a conversation |
| `client.MessagesAPI.ListInboxConversations(ctx)` | List conversations |
| `client.MessagesAPI.ListInboxLabels(ctx)` | List the Page's conversation labels |
| `client.MessagesAPI.CreateInboxConversation(ctx)` | Create conversation |
| `client.MessagesAPI.CreateInboxLabel(ctx)` | Create a conversation label |
| `client.MessagesAPI.GetInboxConversation(ctx)` | Get conversation |
| `client.MessagesAPI.GetInboxConversationMessages(ctx)` | List messages |
| `client.MessagesAPI.GetInboxUnreadCount(ctx)` | Count unread conversations |
| `client.MessagesAPI.GetMessageAttachment(ctx)` | Resolve message attachment |
| `client.MessagesAPI.GetMessengerContact(ctx)` | Get a Messenger contact's language, time zone and gender |
| `client.MessagesAPI.UpdateInboxConversation(ctx)` | Update conversation status |
| `client.MessagesAPI.DeleteInboxConversation(ctx)` | Delete conversation |
| `client.MessagesAPI.DeleteInboxLabel(ctx)` | Delete a conversation label |
| `client.MessagesAPI.DeleteInboxMessage(ctx)` | Delete message |
| `client.MessagesAPI.AcceptConversationRequest(ctx)` | Accept a message request |
| `client.MessagesAPI.AddConversationLabel(ctx)` | Add a label to a conversation |
| `client.MessagesAPI.AddMessageReaction(ctx)` | Add reaction |
| `client.MessagesAPI.EditInboxMessage(ctx)` | Edit message |
| `client.MessagesAPI.MarkConversationRead(ctx)` | Mark a conversation as read |
| `client.MessagesAPI.RemoveConversationLabel(ctx)` | Remove a label from a conversation |
| `client.MessagesAPI.RemoveMessageReaction(ctx)` | Remove reaction |
| `client.MessagesAPI.SearchInboxConversations(ctx)` | Search conversations |
| `client.MessagesAPI.SendInboxMessage(ctx)` | Send message |
| `client.MessagesAPI.SendTypingIndicator(ctx)` | Send typing indicator |
| `client.MessagesAPI.SetConversationThreadControl(ctx)` | Change who answers a conversation (handover) |
| `client.MessagesAPI.UploadMediaDirect(ctx)` | Upload media file |

### Messaging Ads
| Method | Description |
|--------|-------------|
| `client.MessagingAdsAPI.ListAdPresets(ctx)` | List ad presets |
| `client.MessagingAdsAPI.CreateCallAd(ctx)` | Create Click-to-Call ad |
| `client.MessagingAdsAPI.CreateCtwaAd(ctx)` | Create CTWA ad (deprecated) |
| `client.MessagingAdsAPI.CreateMessagingAd(ctx)` | Create messaging ad |

### Metrics
| Method | Description |
|--------|-------------|
| `client.MetricsAPI.GetAccountMetrics(ctx)` | Read follower and post totals per account, platform or scope over time |
| `client.MetricsAPI.GetAdAccountMetrics(ctx)` | Read the uploaded results summed across ad accounts |
| `client.MetricsAPI.GetAdMetrics(ctx)` | Read ad metrics by id, or one ad day by day with breakdowns |
| `client.MetricsAPI.GetAdSetMetrics(ctx)` | Read the delivery metrics of ad sets over a window |
| `client.MetricsAPI.GetCampaignMetrics(ctx)` | Read the delivery metrics or the uploaded results of each campaign over a window |
| `client.MetricsAPI.GetInboxMetrics(ctx)` | Read message volume and response times |
| `client.MetricsAPI.GetInsightMetrics(ctx)` | Read live account or post insights from the platform |
| `client.MetricsAPI.GetMetricsCatalog(ctx)` | List the metrics, groupings and limits of each metrics endpoint |
| `client.MetricsAPI.GetPostMetrics(ctx)` | Read post metrics by id, day by day, as a list, or grouped |
| `client.MetricsAPI.QueryGoogleAds(ctx)` | Run a Google Ads Query Language search on one customer |
| `client.MetricsAPI.QueryGoogleAnalytics(ctx)` | Run a GA4 standard or realtime report on one property |
| `client.MetricsAPI.QueryMetaAds(ctx)` | Run a Meta Marketing API insights query on one ad account |
| `client.MetricsAPI.QueryTikTokAds(ctx)` | Run a TikTok Marketing API report on one advertiser |

### OAuth Server
| Method | Description |
|--------|-------------|
| `client.OAuthServerAPI.GetOAuthUserInfo(ctx)` | Get the signed-in user |
| `client.OAuthServerAPI.DeleteOAuthClient(ctx)` | Delete an OAuth client |
| `client.OAuthServerAPI.ExchangeOAuthToken(ctx)` | Exchange a code or refresh token |
| `client.OAuthServerAPI.RegisterOAuthClient(ctx)` | Register an OAuth client |
| `client.OAuthServerAPI.RevokeOAuthToken(ctx)` | Revoke a token |

### Phone Numbers
| Method | Description |
|--------|-------------|
| `client.PhoneNumbersAPI.ListPhoneNumberCountries(ctx)` | List offerable number countries |
| `client.PhoneNumbersAPI.ListPhoneNumberPortIns(ctx)` | List port-in orders |
| `client.PhoneNumbersAPI.ListPhoneNumberStockWatches(ctx)` | List stock watches |
| `client.PhoneNumbersAPI.ListPhoneNumbers(ctx)` | List phone numbers |
| `client.PhoneNumbersAPI.CreatePhoneNumberKycLink(ctx)` | Create a hosted KYC link |
| `client.PhoneNumbersAPI.CreatePhoneNumberPortIn(ctx)` | Port numbers in |
| `client.PhoneNumbersAPI.CreatePhoneNumberStockWatch(ctx)` | Watch an out-of-stock country |
| `client.PhoneNumbersAPI.GetPhoneNumber(ctx)` | Get phone number |
| `client.PhoneNumbersAPI.GetPhoneNumberClaim(ctx)` | Resolve a number claim |
| `client.PhoneNumbersAPI.GetPhoneNumberKycForm(ctx)` | Get KYC form spec |
| `client.PhoneNumbersAPI.GetPhoneNumberPortClaim(ctx)` | Resolve a port claim |
| `client.PhoneNumbersAPI.GetPhoneNumberPortInOrderRequirements(ctx)` | A port-in order's pending requirements |
| `client.PhoneNumbersAPI.GetPhoneNumberPortInRequirements(ctx)` | Country porting requirements |
| `client.PhoneNumbersAPI.GetPhoneNumberRemediation(ctx)` | Get declined requirements |
| `client.PhoneNumbersAPI.DeletePhoneNumberStockWatch(ctx)` | Stop watching a country |
| `client.PhoneNumbersAPI.CancelPhoneNumberPortIn(ctx)` | Cancel a port-in |
| `client.PhoneNumbersAPI.CheckPhoneNumberAvailability(ctx)` | Check country availability |
| `client.PhoneNumbersAPI.CheckPhoneNumberPortability(ctx)` | Check portability |
| `client.PhoneNumbersAPI.PurchasePhoneNumber(ctx)` | Purchase phone number |
| `client.PhoneNumbersAPI.ReleasePhoneNumber(ctx)` | Release phone number |
| `client.PhoneNumbersAPI.RemediatePhoneNumber(ctx)` | Resubmit a declined number |
| `client.PhoneNumbersAPI.ReplyToPhoneNumberReviewer(ctx)` | Reply to the regulatory reviewer |
| `client.PhoneNumbersAPI.RequestPhoneNumberWhatsAppCode(ctx)` | Request the WhatsApp verification code for a number |
| `client.PhoneNumbersAPI.RespondToPhoneNumberReviewer(ctx)` | Respond to the regulatory reviewer (message + corrections) |
| `client.PhoneNumbersAPI.ReviewPhoneNumberKycPacket(ctx)` | Pre-review a KYC packet |
| `client.PhoneNumbersAPI.SearchAvailablePhoneNumbers(ctx)` | Search available numbers |
| `client.PhoneNumbersAPI.SubmitPhoneNumberKyc(ctx)` | Submit KYC |
| `client.PhoneNumbersAPI.UploadPhoneNumberKycDocument(ctx)` | Upload a KYC document |
| `client.PhoneNumbersAPI.UploadPhoneNumberPortInDocument(ctx)` | Upload a porting document |
| `client.PhoneNumbersAPI.ValidatePhoneNumberKycAddress(ctx)` | Pre-validate KYC address |
| `client.PhoneNumbersAPI.ViewPhoneNumberKycDocument(ctx)` | View a KYC document on file |

### Product Catalogs
| Method | Description |
|--------|-------------|
| `client.ProductCatalogsAPI.ListAdCatalogFeedUploads(ctx)` | List a feed's uploads |
| `client.ProductCatalogsAPI.ListAdCatalogFeeds(ctx)` | List a catalog's product feeds |
| `client.ProductCatalogsAPI.ListAdCatalogProductSets(ctx)` | List a catalog's product sets |
| `client.ProductCatalogsAPI.ListAdCatalogProducts(ctx)` | List a catalog's products |
| `client.ProductCatalogsAPI.ListAdCatalogs(ctx)` | List Meta product catalogs |
| `client.ProductCatalogsAPI.CreateAdCatalog(ctx)` | Create a Meta product catalog |
| `client.ProductCatalogsAPI.CreateAdCatalogFeed(ctx)` | Create a product feed |
| `client.ProductCatalogsAPI.CreateAdCatalogFeedUpload(ctx)` | Fetch a feed file now |
| `client.ProductCatalogsAPI.CreateAdCatalogProduct(ctx)` | Add a product to a catalog |
| `client.ProductCatalogsAPI.CreateAdCatalogProductSet(ctx)` | Create a product set |
| `client.ProductCatalogsAPI.GetAdCatalog(ctx)` | Get a product catalog |
| `client.ProductCatalogsAPI.GetAdCatalogBatch(ctx)` | Get a bulk request's status |
| `client.ProductCatalogsAPI.GetAdCatalogProduct(ctx)` | Get a product |
| `client.ProductCatalogsAPI.UpdateAdCatalogProduct(ctx)` | Update a product |
| `client.ProductCatalogsAPI.UpdateAdCatalogProductSet(ctx)` | Update a product set |
| `client.ProductCatalogsAPI.DeleteAdCatalog(ctx)` | Delete a product catalog |
| `client.ProductCatalogsAPI.DeleteAdCatalogProduct(ctx)` | Delete a product |
| `client.ProductCatalogsAPI.DeleteAdCatalogProductSet(ctx)` | Delete a product set |
| `client.ProductCatalogsAPI.BatchAdCatalogProducts(ctx)` | Create, update or delete products in bulk |

### Products
| Method | Description |
|--------|-------------|
| `client.ProductsAPI.ListProducts(ctx)` | List products |
| `client.ProductsAPI.GetProduct(ctx)` | Get a product |
| `client.ProductsAPI.UpdateProduct(ctx)` | Update a product |

### RCS
| Method | Description |
|--------|-------------|
| `client.RCSAPI.ListRcsAgents(ctx)` | List RCS agents |
| `client.RCSAPI.ListRcsBrands(ctx)` | List RCS brands |
| `client.RCSAPI.ListRcsTestDevices(ctx)` | List RCS test phones |
| `client.RCSAPI.CreateRcsAgent(ctx)` | Request an RCS agent |
| `client.RCSAPI.GetRcsAgent(ctx)` | Get an RCS agent |
| `client.RCSAPI.GetRcsCapabilities(ctx)` | Check RCS capability |
| `client.RCSAPI.UpdateRcsAgent(ctx)` | Update an RCS agent |
| `client.RCSAPI.AddRcsTestDevice(ctx)` | Invite an RCS test phone |
| `client.RCSAPI.DeactivateRcsAgent(ctx)` | Deactivate an RCS agent |
| `client.RCSAPI.RemoveRcsTestDevice(ctx)` | Remove an RCS test phone |
| `client.RCSAPI.RequestRcsAgentLaunch(ctx)` | Send the launch filing |
| `client.RCSAPI.SendRcsMessage(ctx)` | Send an RCS message |
| `client.RCSAPI.UploadRcsAsset(ctx)` | Upload an RCS logo or banner |

### Reach and Frequency
| Method | Description |
|--------|-------------|
| `client.ReachAndFrequencyAPI.CreateRfPrediction(ctx)` | Create reach-frequency prediction |
| `client.ReachAndFrequencyAPI.GetRfPrediction(ctx)` | Get reach-frequency prediction |
| `client.ReachAndFrequencyAPI.CancelRfReservation(ctx)` | Cancel reach-frequency booking |
| `client.ReachAndFrequencyAPI.ReserveRfPrediction(ctx)` | Reserve reach-frequency inventory |

### Reviews (Inbox)
| Method | Description |
|--------|-------------|
| `client.ReviewsAPI.ListInboxReviews(ctx)` | List reviews |
| `client.ReviewsAPI.DeleteInboxReviewReply(ctx)` | Delete review reply |
| `client.ReviewsAPI.ReplyToInboxReview(ctx)` | Reply to review |

### SMS
| Method | Description |
|--------|-------------|
| `client.SMSAPI.ListSmsOptOuts(ctx)` | List SMS opt-outs |
| `client.SMSAPI.ListSmsRegistrations(ctx)` | List carrier registrations |
| `client.SMSAPI.ListSmsSenderIds(ctx)` | List alphanumeric sender IDs |
| `client.SMSAPI.CreateSmsOptOut(ctx)` | Record an SMS opt-out |
| `client.SMSAPI.CreateSmsSenderId(ctx)` | Create an alphanumeric sender ID |
| `client.SMSAPI.GetSmsRegistration(ctx)` | Get a carrier registration |
| `client.SMSAPI.DeleteSmsOptOut(ctx)` | Remove an SMS opt-out |
| `client.SMSAPI.DeleteSmsSenderId(ctx)` | Delete an alphanumeric sender ID |
| `client.SMSAPI.AppealSmsRegistration(ctx)` | Appeal a rejected campaign |
| `client.SMSAPI.DeactivateSmsRegistration(ctx)` | Deactivate a brand/campaign registration |
| `client.SMSAPI.DisableSmsOnNumber(ctx)` | Disable SMS on a number |
| `client.SMSAPI.EnableSmsOnNumber(ctx)` | Enable SMS on a number |
| `client.SMSAPI.LookupSmsNumber(ctx)` | Look up carrier + line type |
| `client.SMSAPI.PreflightSmsRegistration(ctx)` | Pre-check a carrier registration |
| `client.SMSAPI.RequestSmsSenderIdLimitIncrease(ctx)` | Request a higher sender ID daily limit |
| `client.SMSAPI.ResendSmsRegistrationOtp(ctx)` | Re-send the sole-prop OTP |
| `client.SMSAPI.RespondToSmsRegistrationReview(ctx)` | Reply to a change request |
| `client.SMSAPI.ReuseSmsRegistrationForNumber(ctx)` | Add number to SMS registration |
| `client.SMSAPI.SendSms(ctx)` | Send an SMS/MMS |
| `client.SMSAPI.ShareSmsRegistration(ctx)` | Create a registration share link |
| `client.SMSAPI.StartSmsRegistration(ctx)` | Start a carrier registration |
| `client.SMSAPI.UploadSmsOptInProof(ctx)` | Upload opt-in form proof for an appeal |
| `client.SMSAPI.UploadSmsOptInProofFile(ctx)` | Upload opt-in form proof |
| `client.SMSAPI.VerifySmsRegistrationOtp(ctx)` | Submit the sole-prop OTP |

### Sequences
| Method | Description |
|--------|-------------|
| `client.SequencesAPI.ListSequenceEnrollments(ctx)` | List enrollments for a sequence |
| `client.SequencesAPI.ListSequences(ctx)` | List sequences |
| `client.SequencesAPI.CreateSequence(ctx)` | Create sequence |
| `client.SequencesAPI.GetSequence(ctx)` | Get sequence with steps |
| `client.SequencesAPI.UpdateSequence(ctx)` | Update sequence |
| `client.SequencesAPI.DeleteSequence(ctx)` | Delete sequence |
| `client.SequencesAPI.ActivateSequence(ctx)` | Activate sequence |
| `client.SequencesAPI.EnrollContacts(ctx)` | Enroll contacts in a sequence |
| `client.SequencesAPI.PauseSequence(ctx)` | Pause sequence |
| `client.SequencesAPI.UnenrollContact(ctx)` | Unenroll contact |

### Slack
| Method | Description |
|--------|-------------|
| `client.SlackAPI.ListSlackMembers(ctx)` | List Slack workspace members |

### Support Assistant
| Method | Description |
|--------|-------------|
| `client.SupportAssistantAPI.ListSupportAnswers(ctx)` | List a thread's support answers |
| `client.SupportAssistantAPI.GetSupportAnswer(ctx)` | Get a support answer |
| `client.SupportAssistantAPI.AskSupportQuestion(ctx)` | Ask a support question |

### Tracking Tags
| Method | Description |
|--------|-------------|
| `client.TrackingTagsAPI.ListTrackingTagEvents(ctx)` | List conversion events |
| `client.TrackingTagsAPI.ListTrackingTagPartners(ctx)` | List partner businesses of a tag |
| `client.TrackingTagsAPI.ListTrackingTagSharedAccounts(ctx)` | List accounts it is shared with |
| `client.TrackingTagsAPI.ListTrackingTagUsers(ctx)` | List tag users |
| `client.TrackingTagsAPI.ListTrackingTags(ctx)` | List tracking tags |
| `client.TrackingTagsAPI.CreateTrackingTag(ctx)` | Create a tracking tag |
| `client.TrackingTagsAPI.CreateTrackingTagEvent(ctx)` | Create a conversion event |
| `client.TrackingTagsAPI.GetAdTrackingTags(ctx)` | Get ad tracking tags |
| `client.TrackingTagsAPI.GetTrackingTag(ctx)` | Get a tracking tag |
| `client.TrackingTagsAPI.GetTrackingTagDiagnostics(ctx)` | Get tag diagnostics |
| `client.TrackingTagsAPI.GetTrackingTagStats(ctx)` | Get aggregated event stats |
| `client.TrackingTagsAPI.GetTrackingTagStoreInstall(ctx)` | Get store install status |
| `client.TrackingTagsAPI.UpdateAdTrackingTags(ctx)` | Set ad tracking tags |
| `client.TrackingTagsAPI.UpdateTrackingTag(ctx)` | Update a tracking tag |
| `client.TrackingTagsAPI.UpdateTrackingTagEvent(ctx)` | Update a conversion event |
| `client.TrackingTagsAPI.DeleteTrackingTagEvent(ctx)` | Delete a conversion event |
| `client.TrackingTagsAPI.AddTrackingTagSharedAccount(ctx)` | Share with an ad account |
| `client.TrackingTagsAPI.AssignTrackingTagUser(ctx)` | Assign a user to a tag |
| `client.TrackingTagsAPI.InstallTrackingTagOnStore(ctx)` | Install on a Shopify, WordPress, Wix or Webflow site |
| `client.TrackingTagsAPI.RemoveTrackingTagFromStore(ctx)` | Remove from a Shopify, WordPress, Wix or Webflow site |
| `client.TrackingTagsAPI.RemoveTrackingTagSharedAccount(ctx)` | Stop sharing with an account |
| `client.TrackingTagsAPI.RemoveTrackingTagUser(ctx)` | Remove a user from a tag |

### Tracking links
| Method | Description |
|--------|-------------|
| `client.TrackingLinksAPI.ListTrackingLinks(ctx)` | List tracking links |
| `client.TrackingLinksAPI.CreateTrackingLink(ctx)` | Create a tracking link |
| `client.TrackingLinksAPI.GetTrackingLink(ctx)` | Get a tracking link |
| `client.TrackingLinksAPI.GetTrackingLinkStats(ctx)` | Get a tracking link's results |
| `client.TrackingLinksAPI.UpdateTrackingLink(ctx)` | Update a tracking link |
| `client.TrackingLinksAPI.DeleteTrackingLink(ctx)` | Delete a tracking link |
| `client.TrackingLinksAPI.RotateTrackingLinkPostbackToken(ctx)` | Rotate a tracking link's postback URL |

### Treasury
| Method | Description |
|--------|-------------|
| `client.TreasuryAPI.ListPayees(ctx)` | List payees |
| `client.TreasuryAPI.ListPaymentMethods(ctx)` | List saved cards |
| `client.TreasuryAPI.ListTopups(ctx)` | List top-ups |
| `client.TreasuryAPI.ListTransfers(ctx)` | List transfers |
| `client.TreasuryAPI.CreateHostedTopup(ctx)` | Add funds on a hosted payment page |
| `client.TreasuryAPI.CreatePayeeOnboardingLink(ctx)` | Create a payee onboarding link |
| `client.TreasuryAPI.CreatePaymentMethodSetupLink(ctx)` | Get a link to add a card |
| `client.TreasuryAPI.CreateTopup(ctx)` | Add funds |
| `client.TreasuryAPI.CreateTransfer(ctx)` | Create a transfer (removed) |
| `client.TreasuryAPI.GetAutoRecharge(ctx)` | Get auto top-up settings |
| `client.TreasuryAPI.GetBalance(ctx)` | Get balance |
| `client.TreasuryAPI.GetPaymentMethodSetupLink(ctx)` | Get where a card link stands |
| `client.TreasuryAPI.GetPayoutBatch(ctx)` | Get a payout batch |
| `client.TreasuryAPI.GetTopupInvoice(ctx)` | Get a top-up invoice |
| `client.TreasuryAPI.GetTopupReceipt(ctx)` | Get a top-up receipt |
| `client.TreasuryAPI.GetTopupStatement(ctx)` | Get a top-up invoice (alias) |
| `client.TreasuryAPI.GetTransfer(ctx)` | Get a transfer |
| `client.TreasuryAPI.UpdateAutoRecharge(ctx)` | Update auto top-up settings |
| `client.TreasuryAPI.CancelPayoutBatch(ctx)` | Cancel an unpaid payout batch |
| `client.TreasuryAPI.CancelTopup(ctx)` | Cancel a top-up |
| `client.TreasuryAPI.ConfirmPayoutBatch(ctx)` | Confirm a payout batch payment |
| `client.TreasuryAPI.ConfirmTopup(ctx)` | Confirm a top-up |
| `client.TreasuryAPI.PreviewTopup(ctx)` | Preview a top-up's tax |

### Twitter Engagement
| Method | Description |
|--------|-------------|
| `client.TwitterEngagementAPI.GetTweet(ctx)` | Look up a tweet |
| `client.TwitterEngagementAPI.BookmarkPost(ctx)` | Bookmark a tweet |
| `client.TwitterEngagementAPI.FollowUser(ctx)` | Follow a user |
| `client.TwitterEngagementAPI.RemoveBookmark(ctx)` | Remove bookmark |
| `client.TwitterEngagementAPI.RetweetPost(ctx)` | Retweet a post |
| `client.TwitterEngagementAPI.SearchTweets(ctx)` | Search recent tweets |
| `client.TwitterEngagementAPI.UndoRetweet(ctx)` | Undo retweet |
| `client.TwitterEngagementAPI.UnfollowUser(ctx)` | Unfollow a user |

### Validate
| Method | Description |
|--------|-------------|
| `client.ValidateAPI.ValidateMedia(ctx)` | Validate media URL |
| `client.ValidateAPI.ValidatePost(ctx)` | Validate post content |
| `client.ValidateAPI.ValidatePostLength(ctx)` | Validate character count |
| `client.ValidateAPI.ValidateSubreddit(ctx)` | Check subreddit existence |

### Verify
| Method | Description |
|--------|-------------|
| `client.VerifyAPI.CreateVerification(ctx)` | Send a verification code |
| `client.VerifyAPI.GetVerification(ctx)` | Get a verification |
| `client.VerifyAPI.CheckVerification(ctx)` | Check a verification code |

### Voice
| Method | Description |
|--------|-------------|
| `client.VoiceAPI.ListSipTrunks(ctx)` | List SIP trunks |
| `client.VoiceAPI.ListVoiceCalls(ctx)` | List phone calls |
| `client.VoiceAPI.CreateSipTrunk(ctx)` | Create a SIP trunk |
| `client.VoiceAPI.CreateVoiceCall(ctx)` | Place an outbound phone call |
| `client.VoiceAPI.CreateVoiceWebInboundSession(ctx)` | Register a browser to receive calls |
| `client.VoiceAPI.CreateVoiceWebSession(ctx)` | Mint a browser softphone session |
| `client.VoiceAPI.GetSipTrunk(ctx)` | Get a SIP trunk |
| `client.VoiceAPI.GetVoiceCall(ctx)` | Get a phone call |
| `client.VoiceAPI.GetVoiceCallEstimate(ctx)` | Estimate call cost |
| `client.VoiceAPI.GetVoiceCallRecording(ctx)` | Get a call recording |
| `client.VoiceAPI.DeleteSipTrunk(ctx)` | Delete a SIP trunk |
| `client.VoiceAPI.AttachNumberToSipTrunk(ctx)` | Attach a number to a SIP trunk |
| `client.VoiceAPI.DetachNumberFromSipTrunk(ctx)` | Detach a number from its SIP trunk |
| `client.VoiceAPI.DialVoiceWebCall(ctx)` | Dial from the browser softphone |
| `client.VoiceAPI.DisableVoiceOnNumber(ctx)` | Disable phone calling on a number |
| `client.VoiceAPI.EnableVoiceOnNumber(ctx)` | Enable phone calling on a number |
| `client.VoiceAPI.EndVoiceCall(ctx)` | Hang up a live call |
| `client.VoiceAPI.RotateSipTrunkCredentials(ctx)` | Rotate a SIP trunk's password |
| `client.VoiceAPI.TransferVoiceCall(ctx)` | Blind-transfer a live call |

### WhatsApp
| Method | Description |
|--------|-------------|
| `client.WhatsAppAPI.ListWhatsAppAccountEvents(ctx)` | List account notifications |
| `client.WhatsAppAPI.ListWhatsAppCatalogs(ctx)` | List the catalogs linked to a WhatsApp number |
| `client.WhatsAppAPI.ListWhatsAppConversions(ctx)` | List conversion events |
| `client.WhatsAppAPI.ListWhatsAppGroupChats(ctx)` | List active groups |
| `client.WhatsAppAPI.ListWhatsAppGroupJoinRequests(ctx)` | List join requests |
| `client.WhatsAppAPI.CreateWhatsAppDataset(ctx)` | Provision CTWA dataset |
| `client.WhatsAppAPI.CreateWhatsAppGroupChat(ctx)` | Create group |
| `client.WhatsAppAPI.CreateWhatsAppGroupInviteLink(ctx)` | Create invite link |
| `client.WhatsAppAPI.CreateWhatsAppTemplate(ctx)` | Create template |
| `client.WhatsAppAPI.GetWhatsAppBlockStatus(ctx)` | Check if a user is blocked |
| `client.WhatsAppAPI.GetWhatsAppBlockedUsers(ctx)` | List blocked users |
| `client.WhatsAppAPI.GetWhatsAppBusinessProfile(ctx)` | Get business profile |
| `client.WhatsAppAPI.GetWhatsAppCommerceSettings(ctx)` | Get a number's commerce settings |
| `client.WhatsAppAPI.GetWhatsAppConversationalAutomation(ctx)` | Get ice breakers and commands |
| `client.WhatsAppAPI.GetWhatsAppDataset(ctx)` | Get CTWA conversions dataset |
| `client.WhatsAppAPI.GetWhatsAppDisplayName(ctx)` | Get display name status |
| `client.WhatsAppAPI.GetWhatsAppGroupChat(ctx)` | Get group info |
| `client.WhatsAppAPI.GetWhatsAppMedia(ctx)` | Download WhatsApp media |
| `client.WhatsAppAPI.GetWhatsAppTemplate(ctx)` | Get template |
| `client.WhatsAppAPI.GetWhatsAppTemplateById(ctx)` | Get template by id |
| `client.WhatsAppAPI.GetWhatsAppTemplates(ctx)` | List templates |
| `client.WhatsAppAPI.GetWhatsappBusinessUsername(ctx)` | Get business username |
| `client.WhatsAppAPI.GetWhatsappBusinessUsernameSuggestions(ctx)` | Get username suggestions |
| `client.WhatsAppAPI.UpdateWhatsAppBusinessProfile(ctx)` | Update business profile |
| `client.WhatsAppAPI.UpdateWhatsAppCommerceSettings(ctx)` | Update a number's commerce settings |
| `client.WhatsAppAPI.UpdateWhatsAppDisplayName(ctx)` | Request display name change |
| `client.WhatsAppAPI.UpdateWhatsAppGroupChat(ctx)` | Update group settings |
| `client.WhatsAppAPI.UpdateWhatsAppTemplate(ctx)` | Update template |
| `client.WhatsAppAPI.UpdateWhatsAppTemplateById(ctx)` | Update template by id |
| `client.WhatsAppAPI.DeleteWhatsAppConversationalAutomation(ctx)` | Clear ice breakers and commands |
| `client.WhatsAppAPI.DeleteWhatsAppGroupChat(ctx)` | Delete group |
| `client.WhatsAppAPI.DeleteWhatsAppTemplate(ctx)` | Delete template |
| `client.WhatsAppAPI.DeleteWhatsAppTemplateById(ctx)` | Delete template by id |
| `client.WhatsAppAPI.DeleteWhatsappBusinessUsername(ctx)` | Delete business username |
| `client.WhatsAppAPI.AddWhatsAppGroupParticipants(ctx)` | Add participants |
| `client.WhatsAppAPI.ApproveWhatsAppGroupJoinRequests(ctx)` | Approve join requests |
| `client.WhatsAppAPI.BlockWhatsAppUsers(ctx)` | Block users |
| `client.WhatsAppAPI.LinkWhatsAppCatalog(ctx)` | Link a catalog to a WhatsApp number |
| `client.WhatsAppAPI.RegisterWhatsAppNumber(ctx)` | Register a connected WhatsApp number on the Cloud API |
| `client.WhatsAppAPI.RejectWhatsAppGroupJoinRequests(ctx)` | Reject join requests |
| `client.WhatsAppAPI.RemoveWhatsAppGroupParticipants(ctx)` | Remove participants |
| `client.WhatsAppAPI.RequestWhatsAppVerificationCode(ctx)` | Request a Meta re-verification code for a BYO WhatsApp number |
| `client.WhatsAppAPI.SendWhatsAppConversion(ctx)` | Send WhatsApp conversion event |
| `client.WhatsAppAPI.SetWhatsAppConversationalAutomation(ctx)` | Set ice breakers and commands |
| `client.WhatsAppAPI.SetWhatsappBusinessUsername(ctx)` | Set business username |
| `client.WhatsAppAPI.UnblockWhatsAppUsers(ctx)` | Unblock users |
| `client.WhatsAppAPI.UnlinkWhatsAppCatalog(ctx)` | Unlink a catalog from a WhatsApp number |
| `client.WhatsAppAPI.UploadWhatsAppProfilePhoto(ctx)` | Upload profile picture |
| `client.WhatsAppAPI.VerifyWhatsAppNumber(ctx)` | Verify the Meta re-verification code for a BYO WhatsApp number |

### WhatsApp Calling
| Method | Description |
|--------|-------------|
| `client.WhatsAppCallingAPI.ListWhatsAppCalls(ctx)` | List call history for an account |
| `client.WhatsAppCallingAPI.GetWhatsAppCall(ctx)` | Get a single call |
| `client.WhatsAppCallingAPI.GetWhatsAppCallEstimate(ctx)` | Estimate per-minute cost |
| `client.WhatsAppCallingAPI.GetWhatsAppCallPermissions(ctx)` | Check call permission |
| `client.WhatsAppCallingAPI.GetWhatsAppCallRecording(ctx)` | Get a call recording |
| `client.WhatsAppCallingAPI.GetWhatsAppCalling(ctx)` | Get calling config for a number |
| `client.WhatsAppCallingAPI.GetWhatsAppCallingConfig(ctx)` | Get calling config for an account |
| `client.WhatsAppCallingAPI.UpdateWhatsAppCalling(ctx)` | Update calling config |
| `client.WhatsAppCallingAPI.UpdateWhatsAppCallingLegacy(ctx)` | Update calling config |
| `client.WhatsAppCallingAPI.DisableWhatsAppCalling(ctx)` | Disable calling on a number |
| `client.WhatsAppCallingAPI.DisableWhatsAppCallingLegacy(ctx)` | Disable calling on a number |
| `client.WhatsAppCallingAPI.EnableWhatsAppCalling(ctx)` | Enable calling on a number |
| `client.WhatsAppCallingAPI.EnableWhatsAppCallingLegacy(ctx)` | Enable calling on a number |
| `client.WhatsAppCallingAPI.InitiateWhatsAppCall(ctx)` | Initiate outbound call |
| `client.WhatsAppCallingAPI.StartWhatsAppCallerIdVerification(ctx)` | Start caller-ID verification for a customer-brought number |
| `client.WhatsAppCallingAPI.VerifyWhatsAppCallerId(ctx)` | Confirm the caller-ID verification code |

### WhatsApp Flows
| Method | Description |
|--------|-------------|
| `client.WhatsAppFlowsAPI.ListWhatsAppFlowResponses(ctx)` | List flow responses |
| `client.WhatsAppFlowsAPI.ListWhatsAppFlowVersions(ctx)` | List flow versions |
| `client.WhatsAppFlowsAPI.ListWhatsAppFlows(ctx)` | List flows |
| `client.WhatsAppFlowsAPI.CreateWhatsAppFlow(ctx)` | Create flow |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlow(ctx)` | Get flow |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlowJson(ctx)` | Get flow JSON asset |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlowPreview(ctx)` | Get flow preview URL |
| `client.WhatsAppFlowsAPI.GetWhatsAppFlowsEncryptionKey(ctx)` | Get Flows encryption key status |
| `client.WhatsAppFlowsAPI.UpdateWhatsAppFlow(ctx)` | Update flow |
| `client.WhatsAppFlowsAPI.DeleteWhatsAppFlow(ctx)` | Delete flow |
| `client.WhatsAppFlowsAPI.DeprecateWhatsAppFlow(ctx)` | Deprecate flow |
| `client.WhatsAppFlowsAPI.PublishWhatsAppFlow(ctx)` | Publish flow |
| `client.WhatsAppFlowsAPI.SendWhatsAppFlowMessage(ctx)` | Send flow message |
| `client.WhatsAppFlowsAPI.SetWhatsAppFlowsEncryptionKey(ctx)` | Register a Flows encryption key |
| `client.WhatsAppFlowsAPI.UploadWhatsAppFlowJson(ctx)` | Upload flow JSON |

### WhatsApp Phone Numbers
| Method | Description |
|--------|-------------|
| `client.WhatsAppPhoneNumbersAPI.ListWhatsAppNumberCountries(ctx)` | List offerable number countries |
| `client.WhatsAppPhoneNumbersAPI.CreateWhatsAppNumberKycLink(ctx)` | Create a hosted KYC link |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppNumberInfo(ctx)` | Get number status |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppNumberKycForm(ctx)` | Get KYC form spec |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppNumberRemediation(ctx)` | Get declined requirements |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppPhoneNumber(ctx)` | Get phone number |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppPhoneNumbers(ctx)` | List phone numbers |
| `client.WhatsAppPhoneNumbersAPI.GetWhatsAppPricingAnalytics(ctx)` | Get pricing analytics |
| `client.WhatsAppPhoneNumbersAPI.CheckWhatsAppNumberAvailability(ctx)` | Check country availability |
| `client.WhatsAppPhoneNumbersAPI.MoveWhatsAppNumberToProfile(ctx)` | Move a number to another profile |
| `client.WhatsAppPhoneNumbersAPI.PurchaseWhatsAppPhoneNumber(ctx)` | Purchase phone number |
| `client.WhatsAppPhoneNumbersAPI.ReleaseWhatsAppPhoneNumber(ctx)` | Release phone number |
| `client.WhatsAppPhoneNumbersAPI.RemediateWhatsAppNumber(ctx)` | Resubmit a declined number |
| `client.WhatsAppPhoneNumbersAPI.SearchAvailableWhatsAppNumbers(ctx)` | Search available numbers |
| `client.WhatsAppPhoneNumbersAPI.SubmitWhatsAppNumberKyc(ctx)` | Submit KYC |
| `client.WhatsAppPhoneNumbersAPI.UploadWhatsAppNumberKycDocument(ctx)` | Upload a KYC document |
| `client.WhatsAppPhoneNumbersAPI.ValidateWhatsAppNumberKycAddress(ctx)` | Pre-validate KYC address |

### WhatsApp Sandbox
| Method | Description |
|--------|-------------|
| `client.WhatsAppSandboxAPI.ListWhatsAppSandboxSessions(ctx)` | List your sandbox sessions |
| `client.WhatsAppSandboxAPI.CreateWhatsAppSandboxSession(ctx)` | Start a sandbox activation |
| `client.WhatsAppSandboxAPI.DeleteWhatsAppSandboxSession(ctx)` | Revoke a sandbox session |

### WhatsApp Templates
| Method | Description |
|--------|-------------|
| `client.WhatsAppTemplatesAPI.GetWhatsAppLibraryTemplate(ctx)` | Look up a library template |

### Workflows
| Method | Description |
|--------|-------------|
| `client.WorkflowsAPI.ListWorkflowExecutionEvents(ctx)` | Get an execution's timeline |
| `client.WorkflowsAPI.ListWorkflowExecutions(ctx)` | List workflow runs |
| `client.WorkflowsAPI.ListWorkflowVersions(ctx)` | List a workflow's version history |
| `client.WorkflowsAPI.ListWorkflows(ctx)` | List workflows |
| `client.WorkflowsAPI.CreateWorkflow(ctx)` | Create workflow |
| `client.WorkflowsAPI.GetWorkflow(ctx)` | Get workflow with graph |
| `client.WorkflowsAPI.GetWorkflowVersion(ctx)` | Get a specific workflow version |
| `client.WorkflowsAPI.UpdateWorkflow(ctx)` | Update workflow |
| `client.WorkflowsAPI.DeleteWorkflow(ctx)` | Delete workflow |
| `client.WorkflowsAPI.ActivateWorkflow(ctx)` | Activate workflow |
| `client.WorkflowsAPI.DuplicateWorkflow(ctx)` | Duplicate a workflow |
| `client.WorkflowsAPI.PauseWorkflow(ctx)` | Pause workflow |
| `client.WorkflowsAPI.RestoreWorkflowVersion(ctx)` | Restore a workflow version |
| `client.WorkflowsAPI.TakeOverWorkflow(ctx)` | Take over a workflow |
| `client.WorkflowsAPI.TriggerApiCallWorkflow(ctx)` | Start an API-triggered workflow |
| `client.WorkflowsAPI.TriggerWorkflow(ctx)` | Manually start a workflow run |

### Workspaces
| Method | Description |
|--------|-------------|
| `client.WorkspacesAPI.ListWorkspaces(ctx)` | List workspaces |
| `client.WorkspacesAPI.CreateWorkspace(ctx)` | Create workspace |
| `client.WorkspacesAPI.CreateWorkspaceApiKey(ctx)` | Create workspace key |
| `client.WorkspacesAPI.GetWorkspace(ctx)` | Get workspace |
| `client.WorkspacesAPI.UpdateWorkspace(ctx)` | Rename workspace |
| `client.WorkspacesAPI.DeleteWorkspace(ctx)` | Delete workspace |

### iMessage
| Method | Description |
|--------|-------------|
| `client.IMessageAPI.ListImessageAudience(ctx)` | List iMessage audience |
| `client.IMessageAPI.ListImessageAvailableNumbers(ctx)` | List instantly available iMessage numbers |
| `client.IMessageAPI.ListImessageSandboxContacts(ctx)` | List iMessage sandbox contacts |
| `client.IMessageAPI.ListImessageSenderOrders(ctx)` | List iMessage sender orders |
| `client.IMessageAPI.ListImessageSenders(ctx)` | List iMessage senders |
| `client.IMessageAPI.CreateImessageGroup(ctx)` | Start an iMessage group chat |
| `client.IMessageAPI.CreateImessageOptInLink(ctx)` | Create a tracked iMessage opt-in link |
| `client.IMessageAPI.GetImessageGroup(ctx)` | Get an iMessage group |
| `client.IMessageAPI.GetImessageSender(ctx)` | Get iMessage sender status |
| `client.IMessageAPI.UpdateImessageGroup(ctx)` | Rename an iMessage group or change its photo |
| `client.IMessageAPI.UpdateImessageSender(ctx)` | Update an iMessage sender |
| `client.IMessageAPI.AddImessageGroupParticipant(ctx)` | Add a participant to an iMessage group |
| `client.IMessageAPI.AddImessageSandboxContact(ctx)` | Add an iMessage sandbox contact |
| `client.IMessageAPI.CancelImessageSender(ctx)` | Cancel an iMessage sender |
| `client.IMessageAPI.OrderImessageSender(ctx)` | Order a new iMessage sender |
| `client.IMessageAPI.RegisterImessageSender(ctx)` | Register an iMessage sender |
| `client.IMessageAPI.RemoveImessageGroupParticipant(ctx)` | Remove a participant from an iMessage group |
| `client.IMessageAPI.RemoveImessageSandboxContact(ctx)` | Remove an iMessage sandbox contact |
| `client.IMessageAPI.ReserveImessageAvailableNumber(ctx)` | Reserve an available iMessage number |
| `client.IMessageAPI.SetImessageSubscription(ctx)` | Subscribe or opt out an iMessage contact |

### Invites
| Method | Description |
|--------|-------------|
| `client.InvitesAPI.CreateInviteToken(ctx)` | Create invite token |

## Documentation

- [API Reference](https://docs.zernio.com/api-reference)
- [Getting Started Guide](https://docs.zernio.com/quickstart)

## License

MIT

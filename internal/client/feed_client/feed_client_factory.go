package feedclient

import (
	zerodhafeedclient "trading-bot/internal/client/feed_client/zerodha"
)

type FeedClientName string

const (
	ZERODHA FeedClientName = "ZERODHA"
)

func FeedClientFactory(feedClientName FeedClientName) IFeedClient {
	switch feedClientName {
	case ZERODHA:
		return zerodhafeedclient.GetZerodhaFeedClient()
	default:
		return zerodhafeedclient.GetZerodhaFeedClient()
	}
}

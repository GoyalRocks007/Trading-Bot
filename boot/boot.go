package boot

import (
	"trading-bot/internal/client"
	feedclient "trading-bot/internal/client/feed_client"
)

func InitClientRegistery(feedClientName feedclient.FeedClientName, brokers []string) *client.ClientRegistry {
	return client.GetRegistry().
		WithFeedClient(feedClientName).
		WithPublisher(brokers)
}

// Package gossip implements cross-node replication via libp2p pubsub.
//
// Every push publishes a signed message {repo, cid, did, timestamp} to the
// "gitagentic.repos" topic. Subscribed nodes verify the signature and pin
// the CID locally.
package gossip

// Event is a single replication event broadcast on the network.
type Event struct {
	Repo      string `json:"repo"`
	CID       string `json:"cid"`
	DID       string `json:"did"`
	Signature string `json:"sig"`
	Timestamp int64  `json:"ts"`
}

// Publisher publishes Events to the network.
type Publisher interface {
	Publish(e Event) error
}

// Subscriber receives Events from the network.
type Subscriber interface {
	Next() (Event, error)
	Close() error
}

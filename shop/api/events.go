package api

// OrderPlaced is the payload of the event OrderPlacedTopic. The publisher (orders)
// and the subscribers (notifier) share this type, and nothing else.
const OrderPlacedTopic = "order.placed"

type OrderPlaced struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Product string `json:"product"`
	Price   int64  `json:"price"`
}

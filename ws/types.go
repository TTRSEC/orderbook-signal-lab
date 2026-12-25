package ws

type DepthLevel struct {
	Price float64
	Qty   float64
}

type OrderBook struct {
	Bids []DepthLevel
	Asks []DepthLevel
}

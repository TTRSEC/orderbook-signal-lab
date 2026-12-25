package strategy

import "github.com/Malik123807/orderbook-signal-lab/ws"

func BestBid(bids []ws.DepthLevel) (price float64, ok bool) {
	if len(bids) == 0 {
		return 0, false
	}
	best := bids[0].Price
	for _, b := range bids[1:] {
		if b.Price > best {
			best = b.Price
		}
	}
	return best, true
}

func BestAsk(asks []ws.DepthLevel) (price float64, ok bool) {
	if len(asks) == 0 {
		return 0, false
	}
	best := asks[0].Price
	for _, a := range asks[1:] {
		if a.Price < best {
			best = a.Price
		}
	}
	return best, true
}

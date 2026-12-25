package ws

import (
	"fmt"
	"sort"
	"strconv"
)

// Book is a local order book built from Bybit snapshot and delta messages.
// A delta lists only the price levels that changed, so it must be merged into
// the last snapshot. A quantity of 0 removes the level.
type Book struct {
	bids  map[float64]float64
	asks  map[float64]float64
	ready bool
}

// Apply merges one message. It returns false while no snapshot has arrived.
func (b *Book) Apply(msgType string, bids, asks [][]string) (bool, error) {
	switch msgType {
	case "snapshot":
		b.bids = map[float64]float64{}
		b.asks = map[float64]float64{}
		b.ready = true
	case "delta":
		if !b.ready {
			return false, nil
		}
	default:
		return false, fmt.Errorf("unknown message type %q", msgType)
	}
	if err := merge(b.bids, bids); err != nil {
		return false, err
	}
	if err := merge(b.asks, asks); err != nil {
		return false, err
	}
	return true, nil
}

// Top returns the best n levels per side: bids descending, asks ascending.
func (b *Book) Top(n int) OrderBook {
	return OrderBook{
		Bids: top(b.bids, n, func(x, y float64) bool { return x > y }),
		Asks: top(b.asks, n, func(x, y float64) bool { return x < y }),
	}
}

func merge(side map[float64]float64, levels [][]string) error {
	for _, l := range levels {
		if len(l) < 2 {
			return fmt.Errorf("level has %d fields, want 2", len(l))
		}
		price, err := strconv.ParseFloat(l[0], 64)
		if err != nil {
			return fmt.Errorf("price: %w", err)
		}
		qty, err := strconv.ParseFloat(l[1], 64)
		if err != nil {
			return fmt.Errorf("quantity: %w", err)
		}
		if qty == 0 {
			delete(side, price)
		} else {
			side[price] = qty
		}
	}
	return nil
}

func top(side map[float64]float64, n int, better func(x, y float64) bool) []DepthLevel {
	out := make([]DepthLevel, 0, len(side))
	for p, q := range side {
		out = append(out, DepthLevel{Price: p, Qty: q})
	}
	sort.Slice(out, func(i, j int) bool { return better(out[i].Price, out[j].Price) })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

package strategy

import "github.com/Malik123807/orderbook-signal-lab/ws"

func Imbalance(bids, asks []ws.DepthLevel) float64 {
	var bidVol, askVol float64
	for _, b := range bids {
		bidVol += b.Qty
	}
	for _, a := range asks {
		askVol += a.Qty
	}
	if askVol == 0 {
		return 0
	}
	return bidVol / askVol
}

package main

import (
	"log"
	"math"
	"strconv"
	"time"

	"github.com/Malik123807/orderbook-signal-lab/logs/logger"
	"github.com/Malik123807/orderbook-signal-lab/strategy"
	"github.com/Malik123807/orderbook-signal-lab/ws"
)

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func main() {
	symbol := "BTCUSDT"
	obCh := make(chan ws.OrderBook, 1000)

	engine := strategy.NewSignalEngine()
	trend := strategy.NewTrendFilter()

	csvLog, err := logger.NewCSVLogger("logs/ob_signals.csv", []string{
		"ts", "symbol", "best_bid", "best_ask", "mid", "spread",
		"imbalance_raw", "imbalance_clamped", "imb_log", "imb_ema_log",
		"trend_bias", "signal",
	})
	if err != nil {
		log.Fatal("csv logger:", err)
	}
	defer csvLog.Close()

	go ws.StartBybitOrderBook(symbol, obCh)

	lastPrinted := strategy.None

	for ob := range obCh {
		bestBid, ok1 := strategy.BestBid(ob.Bids)
		bestAsk, ok2 := strategy.BestAsk(ob.Asks)
		if !ok1 || !ok2 {
			continue
		}

		spread := bestAsk - bestBid
		if spread < 0 || spread > 50 {
			continue
		}

		mid := (bestBid + bestAsk) / 2.0

		imbRaw := strategy.Imbalance(ob.Bids, ob.Asks)
		if math.IsNaN(imbRaw) || math.IsInf(imbRaw, 0) || imbRaw <= 0 {
			continue
		}
		imbClamped := clamp(imbRaw, 0, 50)

		now := time.Now()
		sig, emaLog, imbLog := engine.Update(now.Unix(), spread, imbRaw)

		bias := trend.Update(mid) // +1 long, -1 short, 0 neutral

		// Trend filtresi: sadece uyumlu sinyal kalsın
		filtered := sig
		if sig == strategy.Long && bias != +1 {
			filtered = strategy.None
		} else if sig == strategy.Short && bias != -1 {
			filtered = strategy.None
		}

		if err := csvLog.Write([]string{
			now.Format(time.RFC3339Nano),
			symbol,
			logger.F64(bestBid),
			logger.F64(bestAsk),
			logger.F64(mid),
			logger.F64(spread),
			logger.F64(imbRaw),
			logger.F64(imbClamped),
			logger.F64(imbLog),
			logger.F64(emaLog),
			strconv.Itoa(bias),
			string(filtered),
		}); err != nil {
			log.Fatal("csv write: ", err)
		}

		if filtered != lastPrinted {
			log.Printf("STATE=%s bias=%d mid=%.2f spread=%.2f emaLog=%.3f (≈imb %.2f)",
				filtered, bias, mid, spread, emaLog, math.Exp(emaLog))
			lastPrinted = filtered
		}
	}
}

package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"time"
)

type Side int

const (
	Flat Side = iota
	Long
	Short
)

type Trade struct {
	Side      Side
	Entry     float64
	EntryTime time.Time
	Exit      float64
	ExitTime  time.Time
	ResultUSD float64
	Reason    string // TP / SL / TIME
	GrossPct  float64
	NetPct    float64
}

func parseFloat(s string) (float64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}

func parseTimeRFC3339Nano(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339Nano, s)
	return t, err == nil
}

func pctMove(from, to float64) float64 { // (to/from)-1
	return (to / from) - 1.0
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func sideStr(s Side) string {
	switch s {
	case Long:
		return "LONG"
	case Short:
		return "SHORT"
	default:
		return "FLAT"
	}
}

func main() {
	csvPath := flag.String("csv", "logs/ob_signals.csv", "CSV path")
	startEquity := flag.Float64("equity", 1.0, "Starting equity (USD)")
	riskPct := flag.Float64("risk", 1.0, "Fraction of equity used per trade (0-1). 1=all-in")
	tpPct := flag.Float64("tp", 0.0030, "Take profit pct")
	slPct := flag.Float64("sl", 0.0015, "Stop loss pct")
	feePct := flag.Float64("fee", 0.0006, "Fee per side")
	slippagePct := flag.Float64("slip", 0.0002, "Slippage per side")
	cooldownSec := flag.Int("cooldown", 1, "Ignore new signals for N seconds after close")
	maxHoldSec := flag.Int("maxhold", 90, "If still losing after N seconds, force close (0=disabled)")
	debugN := flag.Int("debug", 5, "Print first N trades details")
	flag.Parse()

	f, err := os.Open(*csvPath)
	if err != nil {
		fmt.Println("open csv:", err)
		os.Exit(1)
	}
	defer f.Close()

	r := csv.NewReader(f)

	header, err := r.Read()
	if err != nil {
		fmt.Println("read header:", err)
		os.Exit(1)
	}

	col := map[string]int{}
	for i, h := range header {
		col[h] = i
	}

	required := []string{"ts", "best_bid", "best_ask", "signal"}
	for _, k := range required {
		if _, ok := col[k]; !ok {
			fmt.Printf("CSV missing required column: %s\nFound: %v\n", k, header)
			os.Exit(1)
		}
	}

	equity := *startEquity
	peakEquity := equity
	maxDD := 0.0

	side := Flat
	entry := 0.0
	entryTime := time.Time{}
	lastCloseTime := time.Time{}

	totalRows := 0
	badRows := 0
	signalsWhileFlat := 0

	trades := make([]Trade, 0, 2000)
	tpCount := 0
	slCount := 0
	timeCount := 0
	sumDurSec := 0.0

	roundTripCost := 2.0*(*feePct) + 2.0*(*slippagePct)

	closePos := func(exit float64, t time.Time, reason string) {
		positionUSD := equity * (*riskPct)

		var grossPct float64
		if side == Long {
			grossPct = pctMove(entry, exit)
		} else { // Short
			grossPct = -pctMove(entry, exit)
		}
		netPct := grossPct - roundTripCost
		pnl := positionUSD * netPct
		equity += pnl

		trades = append(trades, Trade{
			Side:      side,
			Entry:     entry,
			EntryTime: entryTime,
			Exit:      exit,
			ExitTime:  t,
			ResultUSD: pnl,
			Reason:    reason,
			GrossPct:  grossPct,
			NetPct:    netPct,
		})

		sumDurSec += t.Sub(entryTime).Seconds()

		if reason == "TP" {
			tpCount++
		} else if reason == "SL" {
			slCount++
		} else {
			timeCount++
		}

		if equity > peakEquity {
			peakEquity = equity
		}
		dd := 0.0
		if peakEquity > 0 {
			dd = (peakEquity - equity) / peakEquity
		}
		maxDD = max(maxDD, dd)

		side = Flat
		lastCloseTime = t
	}

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			badRows++
			continue
		}
		totalRows++

		t, ok := parseTimeRFC3339Nano(rec[col["ts"]])
		if !ok {
			continue
		}

		bid, okB := parseFloat(rec[col["best_bid"]])
		ask, okA := parseFloat(rec[col["best_ask"]])
		if !okB || !okA || bid <= 0 || ask <= 0 || ask < bid {
			continue
		}

		sig := rec[col["signal"]]

		// 1) Pozisyon yönetimi
		if side != Flat {
			if side == Long {
				tpPrice := entry * (1.0 + *tpPct)
				slPrice := entry * (1.0 - *slPct)
				exitCandidate := bid

				// normal TP/SL
				if exitCandidate >= tpPrice {
					closePos(exitCandidate, t, "TP")
					continue
				}
				if exitCandidate <= slPrice {
					closePos(exitCandidate, t, "SL")
					continue
				}

				// LOSS-ONLY time stop: sadece zarardaysa kapat
				if *maxHoldSec > 0 && t.Sub(entryTime) >= time.Duration(*maxHoldSec)*time.Second {
					if exitCandidate < entry { // zararda
						closePos(exitCandidate, t, "TIME")
						continue
					}
				}
			} else { // Short
				tpPrice := entry * (1.0 - *tpPct)
				slPrice := entry * (1.0 + *slPct)
				exitCandidate := ask

				if exitCandidate <= tpPrice {
					closePos(exitCandidate, t, "TP")
					continue
				}
				if exitCandidate >= slPrice {
					closePos(exitCandidate, t, "SL")
					continue
				}

				if *maxHoldSec > 0 && t.Sub(entryTime) >= time.Duration(*maxHoldSec)*time.Second {
					if exitCandidate > entry { // short zararda (geri alış daha pahalı)
						closePos(exitCandidate, t, "TIME")
						continue
					}
				}
			}
		}

		// 2) Giriş
		if side == Flat {
			if sig == "LONG" || sig == "SHORT" {
				signalsWhileFlat++
			}

			if !lastCloseTime.IsZero() && t.Sub(lastCloseTime) < time.Duration(*cooldownSec)*time.Second {
				continue
			}

			if sig == "LONG" {
				side = Long
				entry = ask
				entryTime = t
			} else if sig == "SHORT" {
				side = Short
				entry = bid
				entryTime = t
			}
		}
	}

	// Debug
	n := *debugN
	if n > len(trades) {
		n = len(trades)
	}

	fmt.Println("===== PARAMS =====")
	fmt.Printf("tp=%.6f sl=%.6f fee=%.6f slip=%.6f roundTripCost=%.6f cooldown=%d maxhold=%d risk=%.2f\n",
		*tpPct, *slPct, *feePct, *slippagePct, roundTripCost, *cooldownSec, *maxHoldSec, *riskPct)

	fmt.Println("===== FIRST TRADES (debug) =====")
	for i := 0; i < n; i++ {
		tr := trades[i]
		fmt.Printf("#%d %s %s entry=%.2f exit=%.2f gross=%.5f net=%.5f pnl=%.6f reason=%s dur=%.2fs\n",
			i+1,
			tr.EntryTime.Format("15:04:05.000"),
			sideStr(tr.Side),
			tr.Entry,
			tr.Exit,
			tr.GrossPct,
			tr.NetPct,
			tr.ResultUSD,
			tr.Reason,
			tr.ExitTime.Sub(tr.EntryTime).Seconds(),
		)
	}

	// Report
	totalTrades := len(trades)
	wins := 0
	losses := 0
	sumPnL := 0.0
	sumWin := 0.0
	sumLoss := 0.0
	for _, tr := range trades {
		sumPnL += tr.ResultUSD
		if tr.ResultUSD > 0 {
			wins++
			sumWin += tr.ResultUSD
		} else {
			losses++
			sumLoss += tr.ResultUSD
		}
	}

	winRate := 0.0
	if totalTrades > 0 {
		winRate = float64(wins) / float64(totalTrades)
	}

	avgWin := 0.0
	if wins > 0 {
		avgWin = sumWin / float64(wins)
	}
	avgLoss := 0.0
	if losses > 0 {
		avgLoss = sumLoss / float64(losses)
	}

	avgDur := 0.0
	if totalTrades > 0 {
		avgDur = sumDurSec / float64(totalTrades)
	}

	fmt.Println("===== BACKTEST REPORT =====")
	fmt.Printf("CSV: %s\n", *csvPath)
	fmt.Printf("Rows read: %d (malformed and skipped: %d)\n", totalRows, badRows)
	fmt.Printf("Signals seen (LONG/SHORT while flat): %d\n", signalsWhileFlat)
	fmt.Printf("Trades executed: %d\n", totalTrades)
	fmt.Printf("TP: %d | SL: %d | TIME: %d | Avg duration: %.2fs\n", tpCount, slCount, timeCount, avgDur)
	fmt.Printf("Win rate: %.2f%% (%dW / %dL)\n", winRate*100.0, wins, losses)
	fmt.Printf("Avg win:  %.6f USD\n", avgWin)
	fmt.Printf("Avg loss: %.6f USD\n", avgLoss)
	fmt.Printf("Net PnL:  %.6f USD\n", sumPnL)
	fmt.Printf("Start equity: %.6f USD\n", *startEquity)
	fmt.Printf("End equity:   %.6f USD\n", equity)
	fmt.Printf("Max drawdown: %.2f%%\n", maxDD*100.0)

	if math.IsNaN(equity) || math.IsInf(equity, 0) {
		fmt.Println("WARNING: equity invalid (NaN/Inf).")
	}
}

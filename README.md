# orderbook-signal-lab

A Go tool that records Bybit BTCUSDT order book imbalance signals to CSV and backtests them. It places no orders.

## How it works

1. `ws` subscribes to Bybit's public `orderbook.50` stream. It merges delta messages into a local book and reconnects after errors.
2. `strategy` divides bid volume by ask volume over the top 10 levels, takes the logarithm and smooths it with an EMA.
3. The signal turns `LONG` at EMA 0.25 or more, and `SHORT` at -0.25 or less. It returns to `NONE` near 0. A trend filter drops signals against the price trend.
4. `cmd/collector` writes each update to `logs/ob_signals.csv`.
5. `cmd/backtest` replays the CSV with take profit, stop loss, time stop, fees and slippage.

## Usage

Go 1.25.6 or newer is required. No API key is needed.

```bash
go run ./cmd/collector          # stop with Ctrl+C, flushes every 2 seconds
go run ./cmd/backtest -csv logs/ob_signals.csv
go run ./cmd/backtest -h        # all parameters
```

## Tests

```bash
go test ./...
```

The tests cover snapshot and delta merging, imbalance, signal entry and exit, and the trend filter.

## Limits

- The symbol is fixed to BTCUSDT in `cmd/collector/main.go`.
- The backtest assumes fills at the best bid or ask and ignores order size.
- The strategy has no demonstrated profit. This is a learning project and not financial advice.

## License

MIT

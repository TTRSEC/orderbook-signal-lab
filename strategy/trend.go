package strategy

type TrendFilter struct {
	Alpha       float64
	ema         float64
	initialized bool
	Deadband    float64 // USD cinsinden eşik
}

func NewTrendFilter() *TrendFilter {
	return &TrendFilter{
		Alpha:    0.01, // ~50 örneklik yumuşatma (bybit stream hızına göre)
		Deadband: 20.0, // BTCUSDT için ~8$ band (ayarlanabilir)
	}
}

// returns: +1 long bias, -1 short bias, 0 neutral
func (t *TrendFilter) Update(mid float64) int {
	if !t.initialized {
		t.ema = mid
		t.initialized = true
		return 0
	}
	t.ema = t.Alpha*mid + (1.0-t.Alpha)*t.ema

	diff := mid - t.ema
	if diff > t.Deadband {
		return +1
	}
	if diff < -t.Deadband {
		return -1
	}
	return 0
}

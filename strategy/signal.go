package strategy

import "math"

type Signal string

const (
	None  Signal = "NONE"
	Long  Signal = "LONG"
	Short Signal = "SHORT"
)

type SignalEngine struct {
	Alpha       float64
	ema         float64
	initialized bool

	// Histerezis:
	EnterLong  float64
	EnterShort float64
	ExitToNone float64

	MaxSpread float64

	// State
	state      Signal
	stateSince int64

	MinHoldSec int64
}

func NewSignalEngine() *SignalEngine {
	return &SignalEngine{
		Alpha:      0.30,
		EnterLong:  0.25,  // exp(0.25)=1.28
		EnterShort: -0.25, // exp(-0.25)=0.78
		ExitToNone: 0.10,  // |ema| < 0.10 olunca NONE'a dön
		MaxSpread:  2.0,
		state:      None,
		MinHoldSec: 1,
	}
}

// Update returns: (signal, emaLog, imbLog)
// Buradaki "signal", o anki state'tir. (NONE/LONG/SHORT)
func (e *SignalEngine) Update(nowUnix int64, spread float64, imbRaw float64) (Signal, float64, float64) {
	if imbRaw <= 0 {
		return e.state, e.ema, 0
	}

	imbLog := math.Log(imbRaw)

	if !e.initialized {
		e.ema = imbLog
		e.initialized = true
	} else {
		e.ema = e.Alpha*imbLog + (1.0-e.Alpha)*e.ema
	}

	if spread > e.MaxSpread {
		return e.state, e.ema, imbLog
	}

	// min hold
	if e.stateSince != 0 && nowUnix-e.stateSince < e.MinHoldSec {
		return e.state, e.ema, imbLog
	}

	switch e.state {
	case None:
		if e.ema >= e.EnterLong {
			e.state = Long
			e.stateSince = nowUnix
		} else if e.ema <= e.EnterShort {
			e.state = Short
			e.stateSince = nowUnix
		}
	case Long:
		// Also exits when the EMA jumps past the neutral band in one update.
		if e.ema <= e.ExitToNone {
			e.state = None
			e.stateSince = nowUnix
		}
	case Short:
		if e.ema >= -e.ExitToNone {
			e.state = None
			e.stateSince = nowUnix
		}
	}

	return e.state, e.ema, imbLog
}

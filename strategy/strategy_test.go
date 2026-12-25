package strategy

import (
	"testing"

	"github.com/Malik123807/orderbook-signal-lab/ws"
)

func TestImbalance(t *testing.T) {
	got := Imbalance([]ws.DepthLevel{{Price: 1, Qty: 3}, {Price: 1, Qty: 3}}, []ws.DepthLevel{{Price: 2, Qty: 2}})
	if got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
	if Imbalance(nil, nil) != 0 {
		t.Fatal("empty asks must give 0")
	}
}

func TestSignalEntersAndExits(t *testing.T) {
	e := NewSignalEngine()
	if s, _, _ := e.Update(1, 0.1, 2); s != Long {
		t.Fatalf("got %s, want LONG", s)
	}
	var s Signal
	for now := int64(3); now < 40 && s != None; now++ {
		s, _, _ = e.Update(now, 0.1, 1)
	}
	if s != None {
		t.Fatalf("got %s, want NONE after balanced books", s)
	}
}

func TestWideSpreadBlocksEntry(t *testing.T) {
	e := NewSignalEngine()
	if s, _, _ := e.Update(1, e.MaxSpread+1, 5); s != None {
		t.Fatalf("got %s, want NONE", s)
	}
}

func TestTrendFilter(t *testing.T) {
	f := NewTrendFilter()
	f.Update(1000)
	if f.Update(1100) != 1 {
		t.Fatal("want +1 after a jump above the deadband")
	}
}

func TestReversalLeavesLong(t *testing.T) {
	e := NewSignalEngine()
	e.Alpha = 1
	e.Update(1, 0.1, 2)
	if s, _, _ := e.Update(3, 0.1, 0.5); s != None {
		t.Fatalf("got %s, want NONE after a jump past the neutral band", s)
	}
}

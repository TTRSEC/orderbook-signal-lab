package ws

import "testing"

func TestDeltaIsMergedIntoSnapshot(t *testing.T) {
	var b Book
	if ok, _ := b.Apply("delta", [][]string{{"1", "1"}}, nil); ok {
		t.Fatal("delta before a snapshot must be ignored")
	}
	if _, err := b.Apply("snapshot", [][]string{{"100", "1"}, {"99", "2"}}, [][]string{{"101", "3"}, {"102", "4"}}); err != nil {
		t.Fatal(err)
	}
	// Removes bid 100, adds bid 98, leaves asks alone.
	if _, err := b.Apply("delta", [][]string{{"100", "0"}, {"98", "5"}}, nil); err != nil {
		t.Fatal(err)
	}
	got := b.Top(10)
	if len(got.Bids) != 2 || got.Bids[0].Price != 99 || got.Bids[1].Price != 98 {
		t.Fatalf("bids = %+v", got.Bids)
	}
	if len(got.Asks) != 2 || got.Asks[0].Price != 101 {
		t.Fatalf("asks = %+v", got.Asks)
	}
	if n := len(b.Top(1).Bids); n != 1 {
		t.Fatalf("Top(1) returned %d bids", n)
	}
}

func TestApplyRejectsBadInput(t *testing.T) {
	var b Book
	if _, err := b.Apply("snapshot", [][]string{{"x", "1"}}, nil); err == nil {
		t.Fatal("want an error for a non-numeric price")
	}
	if _, err := b.Apply("other", nil, nil); err == nil {
		t.Fatal("want an error for an unknown type")
	}
}

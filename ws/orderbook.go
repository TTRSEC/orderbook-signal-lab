package ws

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	bybitURL     = "wss://stream.bybit.com/v5/public/linear"
	depth        = 10
	pingInterval = 20 * time.Second
	readTimeout  = 60 * time.Second
	maxBackoff   = 30 * time.Second
)

type bybitMsg struct {
	Topic string `json:"topic"`
	Type  string `json:"type"` // snapshot or delta
	Data  struct {
		B [][]string `json:"b"` // [["price","size"], ...]
		A [][]string `json:"a"`
	} `json:"data"`
	Op      string `json:"op"`
	Success *bool  `json:"success"`
	RetMsg  string `json:"ret_msg"`
}

// StartBybitOrderBook streams the top 10 levels to out and reconnects after
// every error. The wait doubles from 1 s to 30 s and resets after a session
// that lasted over a minute. It never returns.
func StartBybitOrderBook(symbol string, out chan<- OrderBook) {
	wait := time.Second
	for {
		start := time.Now()
		err := stream(symbol, out)
		if time.Since(start) > time.Minute {
			wait = time.Second
		}
		log.Printf("bybit: %v, reconnecting in %s", err, wait)
		time.Sleep(wait)
		wait = min(wait*2, maxBackoff)
	}
}

func stream(symbol string, out chan<- OrderBook) error {
	dialer := *websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second
	c, _, err := dialer.Dial(bybitURL, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer c.Close()

	topic := "orderbook.50." + symbol
	if err := c.WriteJSON(map[string]any{"op": "subscribe", "args": []string{topic}}); err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}

	done := make(chan struct{})
	defer close(done)
	go func() {
		t := time.NewTicker(pingInterval)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				if c.WriteJSON(map[string]any{"op": "ping"}) != nil {
					return
				}
			}
		}
	}()

	var book Book
	for {
		_ = c.SetReadDeadline(time.Now().Add(readTimeout))
		_, raw, err := c.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		var m bybitMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return fmt.Errorf("decode: %w", err)
		}
		if m.Op == "subscribe" {
			if m.Success != nil && !*m.Success {
				return fmt.Errorf("subscribe rejected: %s", m.RetMsg)
			}
			log.Println("subscribed:", topic)
			continue
		}
		if m.Topic != topic {
			continue
		}
		ok, err := book.Apply(m.Type, m.Data.B, m.Data.A)
		if err != nil {
			return fmt.Errorf("order book: %w", err)
		}
		if ok {
			out <- book.Top(depth)
		}
	}
}

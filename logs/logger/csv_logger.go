package logger

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"sync"
	"time"
)

type CSVLogger struct {
	mu     sync.Mutex
	f      *os.File
	w      *csv.Writer
	bufw   *bufio.Writer
	ticker *time.Ticker
}

func NewCSVLogger(path string, header []string) (*CSVLogger, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	bufw := bufio.NewWriterSize(f, 1<<20) // 1MB buffer
	w := csv.NewWriter(bufw)

	// dosya boşsa header yaz
	stat, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if stat.Size() == 0 && len(header) > 0 {
		if err := w.Write(header); err != nil {
			f.Close()
			return nil, err
		}
		w.Flush()
		bufw.Flush()
	}

	l := &CSVLogger{
		f:      f,
		w:      w,
		bufw:   bufw,
		ticker: time.NewTicker(2 * time.Second), // 2 sn'de bir flush
	}

	go func() {
		for range l.ticker.C {
			l.Flush()
		}
	}()

	return l, nil
}

func (l *CSVLogger) Write(row []string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(row)
}

func (l *CSVLogger) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.w.Flush()
	_ = l.bufw.Flush()
}

func (l *CSVLogger) Close() error {
	l.ticker.Stop()
	l.Flush()
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.f.Close(); err != nil {
		return err
	}
	return nil
}

func F64(x float64) string {
	return fmt.Sprintf("%.8f", x)
}

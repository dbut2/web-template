package service

import (
	"context"
	"net"
	"net/http"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type slowDB struct {
	started  chan struct{}
	finished atomic.Bool
}

func (d *slowDB) GetPageViews(context.Context) (int32, error) {
	close(d.started)
	time.Sleep(500 * time.Millisecond)
	d.finished.Store(true)
	return 41, nil
}

func (d *slowDB) IncrementPageViews(context.Context) error { return nil }

func TestRunDrainsRequestsBeforeReturning(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()

	db := &slowDB{started: make(chan struct{})}
	stopped := make(chan error, 1)
	go func() { stopped <- New(db).Run(context.Background(), addr) }()
	go func() {
		for {
			resp, err := http.Get("http://" + addr + "/api/v1/pageviews")
			if err == nil {
				_ = resp.Body.Close()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	<-db.started
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
	if !db.finished.Load() {
		t.Fatal("Run returned with a request in flight")
	}
}

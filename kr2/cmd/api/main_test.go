package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestHTTPServerGracefulShutdown(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "ok")
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: mux}
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(listener) }()
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
		_ = server.Close()
	})

	go func() {
		response, err := http.Get("http://" + listener.Addr().String() + "/slow")
		if err == nil {
			_, err = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
		}
		requestDone <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("active HTTP request did not start")
	}

	shutdownDone := make(chan error)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		shutdownDone <- server.Shutdown(ctx)
	}()
	close(release)

	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("active request failed during graceful shutdown: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not complete")
	}
	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("Shutdown() returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Shutdown() did not complete")
	}
	select {
	case err := <-serveDone:
		if err != http.ErrServerClosed {
			t.Fatalf("Serve() error = %v, want http.ErrServerClosed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Serve() goroutine did not exit")
	}

	response, err := http.Get("http://" + listener.Addr().String() + "/slow")
	if err == nil {
		_ = response.Body.Close()
		t.Fatal("server accepted a request after shutdown")
	}
}

package synccloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTransferRedirectRefusedAndURLNeverAppearsInError(t *testing.T) {
	var followed bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/target", 302)
			return
		}
		followed = true
	}))
	defer srv.Close()
	c := NewHTTPClient(testSession{srv.URL}, srv.Client())
	secretURL := srv.URL + "/redirect?signature=private"
	_, _, err := c.transfer(context.Background(), signedTransfer{URL: secretURL, Method: http.MethodGet}, nil)
	if err == nil || followed || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), secretURL) {
		t.Fatal("redirect or error leaked")
	}
}

func TestTransferOversizedAndCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(maxObjectBytes+1))
		w.WriteHeader(200)
	}))
	defer srv.Close()
	c := NewHTTPClient(testSession{srv.URL}, srv.Client())
	_, _, err := c.transfer(context.Background(), signedTransfer{URL: srv.URL, Method: http.MethodGet}, nil)
	if !errors.Is(err, ErrObjectInvalid) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = c.transfer(ctx, signedTransfer{URL: srv.URL, Method: http.MethodGet}, nil)
	if !errors.Is(err, ErrTemporary) {
		t.Fatal(err)
	}
}

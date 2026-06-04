package main

import (
"net/http"
"net/http/httptest"
"testing"
)

func TestHelloHandler(t *testing.T) {
req := httptest.NewRequest(http.MethodGet, "/", nil)
rr := httptest.NewRecorder()

helloHandler(rr, req)

if rr.Code != http.StatusOK {
t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
}

if body := rr.Body.String(); body != "Hello world\n" {
t.Fatalf("expected body %q, got %q", "Hello world\\n", body)
}
}

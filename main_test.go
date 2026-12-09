package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRupiah(t *testing.T) {
	if got := rupiah(25000); got != "Rp25000" {
		t.Fatalf("rupiah(25000) = %q", got)
	}
}

func TestParseValid(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"message":{"content":"{\"transactions\":[{\"type\":\"expense\",\"category\":\"food\",\"description\":\"kopi\",\"amount\":25000}]}"}}]}`))
	}))
	defer srv.Close()
	t.Setenv("AI_BASE_URL", srv.URL)
	t.Setenv("AI_FORMAT", "openai")
	t.Setenv("AI_API_KEY", "test")

	res, e := parse(context.Background(), "beli kopi 25rb")
	if e != nil {
		t.Fatal(e)
	}
	if len(res.Transactions) != 1 || res.Transactions[0].Amount != 25000 {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestParseBadOutputIsMarked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"message":{"content":"maaf, saya tidak mengerti"}}]}`))
	}))
	defer srv.Close()
	t.Setenv("AI_BASE_URL", srv.URL)
	t.Setenv("AI_FORMAT", "openai")
	t.Setenv("AI_API_KEY", "test")

	_, e := parse(context.Background(), "halo")
	if !errors.Is(e, errBadAIOutput) {
		t.Fatalf("expected errBadAIOutput, got %v", e)
	}
}

func TestParseRejectsInvalidAmount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"message":{"content":"{\"transactions\":[{\"type\":\"expense\",\"category\":\"food\",\"description\":\"kopi\",\"amount\":-5}]}"}}]}`))
	}))
	defer srv.Close()
	t.Setenv("AI_BASE_URL", srv.URL)
	t.Setenv("AI_FORMAT", "openai")
	t.Setenv("AI_API_KEY", "test")

	_, e := parse(context.Background(), "x")
	if !errors.Is(e, errBadAIOutput) {
		t.Fatalf("expected errBadAIOutput, got %v", e)
	}
}

func TestSigned(t *testing.T) {
	if got := signed(Transaction{Type: "income", Amount: 8000000}); got != "+Rp8000000" {
		t.Fatalf("income: %q", got)
	}
	if got := signed(Transaction{Type: "expense", Amount: 25000}); got != "-Rp25000" {
		t.Fatalf("expense: %q", got)
	}
}

package resend_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sakib412/ekman/mail"

	"github.com/BinarySUST/binarysust-web/apps/api/internal/resend"
)

type fakeResend struct {
	status int
	reply  string
	got    []map[string]any
	auths  []string
	paths  []string
}

func (f *fakeResend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.auths = append(f.auths, r.Header.Get("Authorization"))
	f.paths = append(f.paths, r.Method+" "+r.URL.Path)
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	f.got = append(f.got, body)
	if f.status != 0 {
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(f.reply))
		return
	}
	_, _ = w.Write([]byte(`{"id":"e1"}`))
}

func newSender(t *testing.T, f *fakeResend) *resend.Sender {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return &resend.Sender{APIKey: "re_test", From: "Binary SUST <noreply@mail.binarysust.org>",
		ReplyTo: "club@example.com", BaseURL: srv.URL}
}

func TestSendPostsTheMessage(t *testing.T) {
	f := &fakeResend{}
	s := newSender(t, f)
	err := s.Send(context.Background(), mail.Message{To: []string{"a@example.com"}, Subject: "Hi", Text: "Hello"})
	if err != nil {
		t.Fatal(err)
	}
	if f.paths[0] != "POST /emails" || f.auths[0] != "Bearer re_test" {
		t.Fatalf("request = %s %s", f.paths[0], f.auths[0])
	}
	b := f.got[0]
	if b["from"] != "Binary SUST <noreply@mail.binarysust.org>" || b["subject"] != "Hi" || b["text"] != "Hello" {
		t.Fatalf("body = %v", b)
	}
	if to, _ := b["to"].([]any); len(to) != 1 || to[0] != "a@example.com" {
		t.Fatalf("to = %v", b["to"])
	}
	if _, ok := b["html"]; ok {
		t.Fatalf("html sent for a text-only message: %v", b)
	}
}

func TestSendUsesTheDefaultReplyTo(t *testing.T) {
	f := &fakeResend{}
	s := newSender(t, f)
	_ = s.Send(context.Background(), mail.Message{To: []string{"a@example.com"}, Subject: "Hi", Text: "x"})
	_ = s.Send(context.Background(), mail.Message{To: []string{"a@example.com"}, Subject: "Hi", Text: "x", ReplyTo: "own@example.com"})
	if f.got[0]["reply_to"] != "club@example.com" || f.got[1]["reply_to"] != "own@example.com" {
		t.Fatalf("reply_to = %v, %v", f.got[0]["reply_to"], f.got[1]["reply_to"])
	}
}

func TestSendReturnsAnErrorWithoutRetrying(t *testing.T) {
	f := &fakeResend{status: http.StatusTooManyRequests, reply: `{"name":"rate_limit_exceeded"}`}
	s := newSender(t, f)
	err := s.Send(context.Background(), mail.Message{To: []string{"a@example.com"}, Subject: "Hi", Text: "x"})
	if err == nil || !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "rate_limit_exceeded") {
		t.Fatalf("err = %v", err)
	}
	if len(f.got) != 1 {
		t.Fatalf("requests = %d, want 1", len(f.got))
	}
}

func TestSendRejectsAnIncompleteMessage(t *testing.T) {
	f := &fakeResend{}
	s := newSender(t, f)
	for _, m := range []mail.Message{
		{Subject: "Hi", Text: "x"},
		{To: []string{"a@example.com"}, Text: "x"},
		{To: []string{"a@example.com"}, Subject: "Hi"},
	} {
		if err := s.Send(context.Background(), m); err == nil {
			t.Fatalf("no error for %+v", m)
		}
	}
	if len(f.got) != 0 {
		t.Fatalf("requests = %d, want 0", len(f.got))
	}
}

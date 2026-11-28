// Package resend sends mail through Resend's HTTPS API (POST /emails).
package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sakib412/ekman/mail"
)

const defaultBaseURL = "https://api.resend.com"

// Sender is a mail.Sender for Resend. From must be on a domain verified in Resend.
type Sender struct {
	APIKey  string
	From    string // "Binary SUST <noreply@mail.binarysust.org>"
	ReplyTo string // used when a Message has no ReplyTo of its own; optional
	BaseURL string // tests point it at a fake; default https://api.resend.com
	Client  *http.Client
}

var _ mail.Sender = (*Sender)(nil)

type request struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text,omitempty"`
	HTML    string   `json:"html,omitempty"`
	ReplyTo string   `json:"reply_to,omitempty"`
}

// Send delivers m in one request. A non-2xx response, rate limits included, is an error; it is
// not retried.
func (s *Sender) Send(ctx context.Context, m mail.Message) error {
	switch {
	case len(m.To) == 0:
		return errors.New("mail: resend: no recipients")
	case strings.TrimSpace(m.Subject) == "":
		return errors.New("mail: resend: empty subject")
	case m.Text == "" && m.HTML == "":
		return errors.New("mail: resend: empty body")
	}
	body := request{From: s.From, To: m.To, Subject: m.Subject, Text: m.Text, HTML: m.HTML, ReplyTo: m.ReplyTo}
	if body.ReplyTo == "" {
		body.ReplyTo = s.ReplyTo
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	base := s.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(base, "/")+"/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("mail: resend: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("mail: resend: status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

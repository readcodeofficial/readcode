package gateway

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Client sends messages through the gateway.
type Client struct {
	Config Config
	HTTP   interface {
		Do(*http.Request) (*http.Response, error)
	}
}

// Send posts one message and returns the gateway's status code.
func (c *Client) Send(ctx context.Context, to, text string) (int, error) {
	form := url.Values{"to": {to}, "body": {text}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.Config.Endpoint+"/accounts/"+c.Config.AccountID+"/messages", strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.Config.AccountID, c.Config.AuthToken.Reveal())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, fmt.Errorf("send to %s: %w", to, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

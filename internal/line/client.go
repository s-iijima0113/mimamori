package line

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
)

const pushMessageURL = "https://api.line.me/v2/bot/message/push"

type Client struct {
	channelSecret string
	accessToken   string
	httpClient    *http.Client
}

func NewClient(channelSecret, accessToken string) *Client {
	return &Client{
		channelSecret: channelSecret,
		accessToken:   accessToken,
		httpClient:    &http.Client{},
	}
}

func (c *Client) VerifySignature(body []byte, signature string) bool {
	mac := hmac.New(sha256.New, []byte(c.channelSecret))
	mac.Write(body)
	computed := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(computed), []byte(signature))
}

func (c *Client) SendTextMessage(ctx context.Context, groupID, text string) error {
	payload := map[string]any{
		"to": groupID,
		"messages": []map[string]string{
			{"type": "text", "text": text},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, pushMessageURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("LINE API error: status %d", resp.StatusCode)
	}
	return nil
}

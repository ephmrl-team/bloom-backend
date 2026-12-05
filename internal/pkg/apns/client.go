package apns

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type Client struct {
	keyID       string
	teamID      string
	topic       string
	environment string
	privateKey  *ecdsa.PrivateKey
	httpClient  *http.Client
	token       string
	tokenExpiry time.Time
	tokenMu     sync.Mutex
}

func NewClient(keyID, teamID, keyPath, topic, environment string) (*Client, error) {
	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("read apns key: %w", err)
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, fmt.Errorf("decode apns key")
	}

	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse apns key: %w", err)
	}

	privateKey, ok := parsedKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("invalid apns key type")
	}

	return &Client{
		keyID:       keyID,
		teamID:      teamID,
		topic:       topic,
		environment: environment,
		privateKey:  privateKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				ForceAttemptHTTP2: true,
			},
		},
	}, nil
}

func (c *Client) Send(ctx context.Context, device *domain.PushDevice, payload []byte, collapseID string) error {
	environment := device.Environment
	if environment == "" {
		environment = c.environment
	}

	baseURL := "https://api.push.apple.com"
	if environment == "sandbox" {
		baseURL = "https://api.sandbox.push.apple.com"
	}

	url := fmt.Sprintf("%s/3/device/%s", baseURL, device.Token)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}

	token, err := c.providerToken()
	if err != nil {
		return err
	}

	req.Header.Set("authorization", "bearer "+token)
	req.Header.Set("apns-topic", c.topic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	req.Header.Set("content-type", "application/json")
	if collapseID != "" {
		req.Header.Set("apns-collapse-id", collapseID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	var response struct {
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(body, &response)

	return &Error{
		StatusCode: resp.StatusCode,
		Reason:     response.Reason,
		Body:       string(body),
	}
}

func (c *Client) IsUnregistered(err error) bool {
	return IsUnregistered(err)
}

func (c *Client) providerToken() (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	now := time.Now()
	if c.token != "" && now.Before(c.tokenExpiry) {
		return c.token, nil
	}

	claims := jwt.MapClaims{
		"iss": c.teamID,
		"iat": now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = c.keyID

	signedToken, err := token.SignedString(c.privateKey)
	if err != nil {
		return "", err
	}

	c.token = signedToken
	c.tokenExpiry = now.Add(50 * time.Minute)
	return c.token, nil
}

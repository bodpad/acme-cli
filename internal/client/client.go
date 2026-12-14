package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Order struct {
	ID         string `json:"id"`
	Country    string `json:"country"`
	TotalCents int64  `json:"total_cents"`
}

type Client struct {
	base  string
	token string
	http  *http.Client
}

func New(base, token string) *Client {
	if base == "" {
		base = "http://localhost:3001"
	}
	return &Client{base: base, token: token, http: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Client) Orders(date string) ([]Order, error) {
	req, err := http.NewRequest("GET", c.base+"/orders?date="+date, nil)
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == 401 {
		return nil, fmt.Errorf("orders API refused the token; set ACME_TOKEN")
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("orders API answered %d", res.StatusCode)
	}
	var body struct {
		Orders []Order `json:"orders"`
	}
	return body.Orders, json.NewDecoder(res.Body).Decode(&body)
}

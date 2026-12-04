package req

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
    CLIENT_TIMEOUT = 30 * time.Second
	MAX_BODY_SIZE = 10 * 1024 * 1024
)


type Client struct {
    httpClient *http.Client
	request *http.Request
}

func NewGet(url string) (*Client, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("new get request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
    c := &Client{
		httpClient: &http.Client{
			Timeout: CLIENT_TIMEOUT,
		},
		request: req,
	}
	return c, nil
}

func NewPost(url string) (*Client, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, nil)
	if err != nil {
		return nil, fmt.Errorf("new post request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
    c := &Client{
		httpClient: &http.Client{
			Timeout: CLIENT_TIMEOUT,
		},
		request: req,
	}
	return c, nil
}

func (c *Client)SetContext(ctx context.Context) *Client {
	if ctx != nil {
		c.request.WithContext(ctx)
	}
	return c
}

func (c *Client)SetTimeout(timeout time.Duration) *Client {
	c.httpClient.Timeout = timeout
	return c
}

func (c *Client)SetHeader(key, value string) *Client {
	c.request.Header.Set(key, value)
	return c
}

func (c *Client)AddHeader(key, value string) *Client {
	c.request.Header.Add(key, value)
	return c
}

func (c *Client)ClearHeader() *Client {
	c.request.Header = make(http.Header, 10)
	return c
}

func (c *Client)DelHeader(key string) *Client {
	c.request.Header.Del(key)
	return c
}

func (c *Client)GetHeader(key string) []string {
	headers := c.request.Header.Values(key)
	return append(make([]string, 0, len(headers)), headers...)
}

func (c *Client)GetHeaders() map[string][]string {
	return c.request.Header.Clone()
}

func (c *Client)AddParams(params map[string][]string) *Client {
	q := c.request.URL.Query()
	for k, vals := range params {
		for _, v := range vals {
            q.Add(k, v)
		}
	}
	c.request.URL.RawQuery = q.Encode()
	return c
}

func (c *Client)GetUrl() string {
	return c.request.URL.String()
}

func (c *Client)SetBody(body []byte) *Client {
    if len(body) == 0 {
		c.request.Body = nil
		c.request.ContentLength = 0
		c.request.GetBody = nil
		return c
	}

	payload := append(make([]byte, 0, len(body)), body...)
	c.request.Body = io.NopCloser(bytes.NewReader(payload))
	c.request.ContentLength = int64(len(payload))
	c.request.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(payload)), nil
	}
	return c
}

func (c *Client)AddCookie(cookie map[string]string) *Client {
	for k, v := range cookie {
        c.request.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	return c
}

func (c *Client)Do() (*http.Response, error) {
	return c.httpClient.Do(c.request)
}

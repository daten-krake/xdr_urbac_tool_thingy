package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
)

// Client is a thin wrapper around azcore.TokenCredential for calling Microsoft Graph.
type Client struct {
	cred   azcore.TokenCredential
	scopes []string
}

// NewClient returns a Graph client that authenticates with the given credential and scopes.
func NewClient(cred azcore.TokenCredential, scopes []string) *Client {
	return &Client{cred: cred, scopes: scopes}
}

func (c *Client) do(method, uri string, body interface{}) ([]byte, int, error) {
	ctx := context.Background()

	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: c.scopes})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to acquire token: %w", err)
	}

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, uri, reqBody)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	if resp.StatusCode >= 400 {
		return respBody, resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, resp.StatusCode, nil
}

// Get performs a GET request and returns the response body.
func (c *Client) Get(uri string) ([]byte, error) {
	data, _, err := c.do("GET", uri, nil)
	return data, err
}

// Post performs a POST request and returns the response body.
func (c *Client) Post(uri string, body interface{}) ([]byte, error) {
	data, _, err := c.do("POST", uri, body)
	return data, err
}

// Patch performs a PATCH request.
func (c *Client) Patch(uri string, body interface{}) error {
	_, _, err := c.do("PATCH", uri, body)
	return err
}

// Delete performs a DELETE request.
func (c *Client) Delete(uri string) error {
	_, _, err := c.do("DELETE", uri, nil)
	return err
}

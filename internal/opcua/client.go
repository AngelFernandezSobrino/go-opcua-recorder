package opcua

import (
	"context"
	"fmt"

	opcua "github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

type Client struct {
	client *opcua.Client
}

func New(endpoint string) (*Client, error) {
	client, err := opcua.NewClient(endpoint, opcua.SecurityMode(ua.MessageSecurityModeNone))
	if err != nil {
		return nil, err
	}
	return &Client{client: client}, nil
}

func (c *Client) Connect(ctx context.Context) error {
	return c.client.Connect(ctx)
}

func (c *Client) Close(ctx context.Context) error {
	return c.client.Close(ctx)
}

func (c *Client) ReadValue(ctx context.Context, nodeID string) (any, error) {
	id, err := ua.ParseNodeID(nodeID)
	if err != nil {
		return nil, fmt.Errorf("parse node id %q: %w", nodeID, err)
	}

	value, err := c.client.Node(id).Value(ctx)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}
	return value.Value(), nil
}
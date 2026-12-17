package linode

import (
	"context"
	"errors"
	"strconv"
	"time"
)

type Instance struct {
	ID      int           `json:"id"`
	Label   string        `json:"label"`
	Region  string        `json:"region"`
	Type    string        `json:"type"`
	Status  string        `json:"status"`
	IPv4    []string      `json:"ipv4"`
	Created time.Time     `json:"created"`
	Updated time.Time     `json:"updated"`
	Specs   InstanceSpecs `json:"specs"`
}

type InstanceSpecs struct {
	Disk     int `json:"disk"`
	Memory   int `json:"memory"`
	Transfer int `json:"transfer"`
	VCPUs    int `json:"vcpus"`
	GPUs     int `json:"gpus"`
}

func (c *Client) ListInstances(ctx context.Context, opts ListOptions) (*Page[Instance], error) {
	query, err := opts.query()
	if err != nil {
		return nil, err
	}

	page := new(Page[Instance])
	if err := c.get(ctx, "/linode/instances", query, opts.Filter, page); err != nil {
		return nil, err
	}
	return page, nil
}

func (c *Client) ListAllInstances(ctx context.Context, opts ListOptions) ([]Instance, error) {
	first, err := c.ListInstances(ctx, opts)
	if err != nil {
		return nil, err
	}

	all := append([]Instance(nil), first.Data...)
	currentPage := first.Page
	if currentPage == 0 {
		currentPage = opts.Page
	}
	if currentPage == 0 {
		currentPage = 1
	}

	for page := currentPage + 1; page <= first.Pages; page++ {
		nextOpts := opts
		nextOpts.Page = page
		next, err := c.ListInstances(ctx, nextOpts)
		if err != nil {
			return nil, err
		}
		all = append(all, next.Data...)
	}

	return all, nil
}

func (c *Client) GetInstance(ctx context.Context, id int) (*Instance, error) {
	if id <= 0 {
		return nil, errors.New("instance ID must be positive")
	}

	instance := new(Instance)
	path := "/linode/instances/" + strconv.Itoa(id)
	if err := c.get(ctx, path, nil, nil, instance); err != nil {
		return nil, err
	}
	return instance, nil
}

package linode

import "context"

type Region struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Country      string   `json:"country"`
	Capabilities []string `json:"capabilities"`
	Status       string   `json:"status"`
	SiteType     string   `json:"site_type"`
}

func (c *Client) ListRegions(ctx context.Context) ([]Region, error) {
	page := new(Page[Region])
	if err := c.get(ctx, "/regions", nil, nil, page); err != nil {
		return nil, err
	}
	return page.Data, nil
}

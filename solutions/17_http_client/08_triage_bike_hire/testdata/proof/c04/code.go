package c04

import "context"

func (c *Client) Locations(ctx context.Context, bikes []string) (map[string]Location, error) {
	found := make(map[string]Location, len(bikes))
	for _, bike := range bikes {
		loc, err := c.Location(ctx, bike)
		if err != nil {
			return nil, err
		}
		found[bike] = loc
	}
	return found, nil
}

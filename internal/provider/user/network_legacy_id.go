package user

import (
	"context"
	"fmt"
	"regexp"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// legacyObjectID matches a pre-Network-11 MongoDB ObjectId (24 hex characters).
var legacyObjectID = regexp.MustCompile(`^[0-9a-f]{24}$`)

// canonicalNetworkID maps a network ID the controller returns for a user to the
// network's current `_id`. UniFi Network 11 re-keyed networks with UUIDs and keeps
// the old ObjectId as `legacy_id`; users created before the migration still carry
// the legacy ID, and the controller accepts either form. Without this mapping every
// such user plans a `network_id` change that only rewrites the same network in its
// new form. IDs that are not legacy ObjectIds, or that match no network, pass through.
func canonicalNetworkID(ctx context.Context, c *base.Client, site, id string) (string, error) {
	if !legacyObjectID.MatchString(id) {
		return id, nil
	}
	var respBody struct {
		Data []struct {
			ID       string `json:"_id"`
			LegacyID string `json:"legacy_id"`
		} `json:"data"`
	}
	if err := c.Get(ctx, fmt.Sprintf("s/%s/rest/networkconf", site), nil, &respBody); err != nil {
		return "", err
	}
	for _, n := range respBody.Data {
		if n.LegacyID == id && n.ID != "" {
			return n.ID, nil
		}
	}
	return id, nil
}

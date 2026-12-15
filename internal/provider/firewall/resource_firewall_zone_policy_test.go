package firewall

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFirewallZonePolicyIndexReadOnly is the primary, controller-free regression
// lock for issue #122. The `index` attribute MUST be Computed-only (no Optional,
// no Default) so the Plugin Framework marks it unknown on update; re-adding a
// default (as in v1.0.0, which set StaticInt64(10000)) reintroduces the
// "Provider produced inconsistent result after apply: .index" error when the
// controller renumbers policies. This test fails immediately if that regresses.
func TestFirewallZonePolicyIndexReadOnly(t *testing.T) {
	var resp resource.SchemaResponse
	NewFirewallZonePolicyResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "schema build returned diagnostics: %v", resp.Diagnostics)

	attr, ok := resp.Schema.Attributes["index"]
	require.True(t, ok, "expected an `index` attribute in the schema")

	indexAttr, ok := attr.(schema.Int64Attribute)
	require.True(t, ok, "expected `index` to be an Int64Attribute, got %T", attr)

	assert.True(t, indexAttr.Computed, "`index` must be Computed")
	assert.False(t, indexAttr.Optional, "`index` must not be Optional (it is controller-assigned)")
	assert.False(t, indexAttr.Required, "`index` must not be Required")
	assert.Nil(t, indexAttr.Default, "`index` must not declare a Default; a default suppresses unknown-marking on update and reintroduces issue #122")
}

func TestNewFirewallPolicyTargetModelPort(t *testing.T) {
	t.Run("SinglePortRoundTrips", func(t *testing.T) {
		m := NewFirewallPolicyTargetModel(t.Context(), "", nil, nil, false, false, false, "8443", "", "zone1")
		assert.Equal(t, "8443", m.Port.ValueString())
	})

	t.Run("EmptyPortIsNull", func(t *testing.T) {
		m := NewFirewallPolicyTargetModel(t.Context(), "", nil, nil, false, false, false, "", "", "zone1")
		assert.True(t, m.Port.IsNull())
	})

	t.Run("RangesAndListsRoundTrip", func(t *testing.T) {
		// UniFi Network 11 policies migrated from legacy rules use ranges and
		// lists; they must read back exactly so imports plan clean.
		for _, port := range []string{"1935-1937", "319-320,6000-7011,49152-65535"} {
			m := NewFirewallPolicyTargetModel(t.Context(), "", nil, nil, false, false, false, port, "", "zone1")
			assert.Equal(t, port, m.Port.ValueString())
		}
	})
}

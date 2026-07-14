package executor

import (
	"context"
	"encoding/json"
	"testing"

	kkComps "github.com/Kong/sdk-konnect-go/models/components"
	"github.com/kong/kongctl/internal/declarative/planner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrUnresolvedRef(t *testing.T) {
	err := errUnresolvedRef(planner.FieldDefaultApplicationStrategyID, "__REF__:default-strategy#id")

	assert.EqualError(
		t,
		err,
		"unresolved reference for default_application_auth_strategy_id: __REF__:default-strategy#id",
	)
}

func TestPortalAdapterMapUpdateFieldsKeepsPatchPayloadSparse(t *testing.T) {
	t.Parallel()

	adapter := NewPortalAdapter(nil)
	execCtx := NewExecutionContext(&planner.PlannedChange{
		Namespace: "default",
	})
	fields := map[string]any{
		planner.FieldName:                    "My First Portal",
		planner.FieldAutoApproveApplications: true,
		planner.FieldDefaultAPIVisibility:    "private",
	}

	var update kkComps.UpdatePortal
	require.NoError(t, adapter.MapUpdateFields(context.Background(), execCtx, fields, &update, nil))

	payloadBytes, err := json.Marshal(update)
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal(payloadBytes, &payload))

	assert.Equal(t, "My First Portal", payload["name"])
	assert.Equal(t, true, payload["auto_approve_applications"])
	assert.Equal(t, "private", payload["default_api_visibility"])
	assert.NotContains(t, payload, "authentication_enabled")
	assert.NotContains(t, payload, "auto_approve_developers")
	assert.NotContains(t, payload, "rbac_enabled")
	assert.NotContains(t, payload, "sipr_enabled")
	assert.NotContains(t, payload, "notifications_developer_pii_visibility_enabled")
}

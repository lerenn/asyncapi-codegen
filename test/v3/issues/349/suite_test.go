//go:generate go run ../../../../cmd/asyncapi-codegen -g types -p issue349 -i asyncapi.yaml -o ./asyncapi.gen.go
package issue349

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An allOf that references another allOf must be merged recursively: the
// resulting struct has the fields of every level.
func TestNestedAllOfIsMergedRecursively(t *testing.T) {
	abc := "abc"
	id := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	event := ClientCreatedEventSchema{
		Uuid:    id.String(),
		Time:    now,
		Name:    "client_created",
		Payload: ClientSchema{ClientUuid: &abc},
	}

	b, err := json.Marshal(event)
	require.NoError(t, err)

	var decoded ClientCreatedEventSchema
	require.NoError(t, json.Unmarshal(b, &decoded))
	assert.Equal(t, event, decoded)
}

// A single-level allOf must keep working.
func TestSingleLevelAllOf(t *testing.T) {
	abc := "abc"
	event := ClientDeletedEventSchema{
		Uuid:    uuid.NewString(),
		Time:    time.Now().UTC().Truncate(time.Second),
		Name:    "client_deleted",
		Payload: ClientSchema{ClientUuid: &abc},
	}

	b, err := json.Marshal(event)
	require.NoError(t, err)

	var decoded ClientDeletedEventSchema
	require.NoError(t, json.Unmarshal(b, &decoded))
	assert.Equal(t, event, decoded)
}

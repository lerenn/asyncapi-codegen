//go:generate go run ../../../../cmd/asyncapi-codegen -g types -p issue343 -i ./asyncapi.yaml -o ./asyncapi.gen.go
package issue343

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnumHeadersRoundTrip(t *testing.T) {
	optional := OptionalKindPropertyFromHeadersFromEventMessageDeleted
	id := "1234"

	msg := EventMessage{}
	msg.Headers.RequiredKind = RequiredKindPropertyFromHeadersFromEventMessageCreated
	msg.Headers.OptionalKind = &optional
	msg.Payload.Id = &id

	bMsg, err := msg.toBrokerMessage()
	require.NoError(t, err)
	assert.Equal(t, []byte("created"), bMsg.Headers["required_kind"])
	assert.Equal(t, []byte("deleted"), bMsg.Headers["optional_kind"])

	decoded, err := brokerMessageToEventMessage(bMsg)
	require.NoError(t, err)
	assert.Equal(t, RequiredKindPropertyFromHeadersFromEventMessageCreated, decoded.Headers.RequiredKind)
	require.NotNil(t, decoded.Headers.OptionalKind)
	assert.Equal(t, OptionalKindPropertyFromHeadersFromEventMessageDeleted, *decoded.Headers.OptionalKind)
	require.NotNil(t, decoded.Payload.Id)
	assert.Equal(t, id, *decoded.Payload.Id)
}

func TestEnumHeadersOptionalAbsent(t *testing.T) {
	msg := EventMessage{}
	msg.Headers.RequiredKind = RequiredKindPropertyFromHeadersFromEventMessageDeleted

	bMsg, err := msg.toBrokerMessage()
	require.NoError(t, err)
	_, ok := bMsg.Headers["optional_kind"]
	assert.False(t, ok)

	decoded, err := brokerMessageToEventMessage(bMsg)
	require.NoError(t, err)
	assert.Equal(t, RequiredKindPropertyFromHeadersFromEventMessageDeleted, decoded.Headers.RequiredKind)
	assert.Nil(t, decoded.Headers.OptionalKind)
}

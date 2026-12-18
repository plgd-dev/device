// ************************************************************************
// Copyright (C) 2026 plgd.dev, s.r.o.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
// ************************************************************************

package cipher_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	cryptosuite "github.com/pion/dtls/v4/pkg/crypto/ciphersuite"
	"github.com/pion/dtls/v4/pkg/protocol"
	"github.com/plgd-dev/device/v2/client/core/otm/just-works/cipher"
	"github.com/stretchr/testify/require"
)

type keyMaterial struct {
	role cryptosuite.EndpointRole
}

func (keyMaterial) MasterSecret() []byte             { return bytes.Repeat([]byte{1}, 48) }
func (keyMaterial) ClientRandom() []byte             { return bytes.Repeat([]byte{2}, 32) }
func (keyMaterial) ServerRandom() []byte             { return bytes.Repeat([]byte{3}, 32) }
func (m keyMaterial) Role() cryptosuite.EndpointRole { return m.role }

type record struct {
	number uint64
}

func (r record) RecordNumber() uint64 { return r.number }

// AuthenticationData returns the DTLS 1.2 MAC input: epoch and sequence number,
// type, version and length (RFC 6347, section 4.1.2.1).
func (r record) AuthenticationData(recordLen int) ([]byte, error) {
	data := make([]byte, 13)
	binary.BigEndian.PutUint64(data, r.number)
	data[8] = byte(protocol.ContentTypeApplicationData)
	data[9] = protocol.Version1_2.Major()
	data[10] = protocol.Version1_2.Minor()
	binary.BigEndian.PutUint16(data[11:], uint16(recordLen)) //nolint:gosec
	return data, nil
}

func newProtections(t *testing.T) (cryptosuite.Protection, cryptosuite.Protection) {
	t.Helper()
	suite, err := cipher.NewTLSAecdhAes128Sha256V4(0xff00)
	require.NoError(t, err)
	require.Equal(t, cryptosuite.ID(0xff00), suite.ID())
	require.Equal(t, cryptosuite.AuthenticationTypeAnonymous, suite.AuthenticationType())
	require.True(t, suite.Capabilities().SupportsVersion(protocol.Version1_2))
	require.False(t, suite.Capabilities().SupportsVersion(protocol.Version1_3))

	client, err := suite.NewConnectionProtection(keyMaterial{role: cryptosuite.EndpointRoleClient})
	require.NoError(t, err)
	server, err := suite.NewConnectionProtection(keyMaterial{role: cryptosuite.EndpointRoleServer})
	require.NoError(t, err)
	return client, server
}

func TestTLSAecdhAes128Sha256V4SealOpen(t *testing.T) {
	client, server := newProtections(t)

	for _, size := range []int{0, 1, 15, 16, 17, 31, 32, 33, 1024} {
		plaintext := bytes.Repeat([]byte{0x5a}, size)
		rec := record{number: uint64(size)} //nolint:gosec

		protected, err := client.Seal(rec, plaintext)
		require.NoError(t, err)
		require.Zero(t, len(protected)%16)
		opened, err := server.Open(rec, protected)
		require.NoError(t, err)
		require.Equal(t, plaintext, opened)

		protected, err = server.Seal(rec, plaintext)
		require.NoError(t, err)
		opened, err = client.Open(rec, protected)
		require.NoError(t, err)
		require.Equal(t, plaintext, opened)
	}
}

func TestTLSAecdhAes128Sha256V4OpenRejects(t *testing.T) {
	client, server := newProtections(t)
	rec := record{number: 7}
	protected, err := client.Seal(rec, []byte("hello"))
	require.NoError(t, err)

	// a record sealed in the same direction cannot be opened
	_, err = client.Open(rec, protected)
	require.ErrorIs(t, err, cryptosuite.ErrAuthenticationFailed)

	// another record number changes the MAC
	_, err = server.Open(record{number: 8}, protected)
	require.ErrorIs(t, err, cryptosuite.ErrAuthenticationFailed)

	// every modified byte is detected
	for i := range protected {
		modified := bytes.Clone(protected)
		modified[i] ^= 0x01
		_, err = server.Open(rec, modified)
		require.ErrorIs(t, err, cryptosuite.ErrAuthenticationFailed, "byte %d", i)
	}

	// truncated or not block aligned records are rejected
	_, err = server.Open(rec, protected[:len(protected)-1])
	require.ErrorIs(t, err, cryptosuite.ErrAuthenticationFailed)
	_, err = server.Open(rec, protected[:16])
	require.ErrorIs(t, err, cryptosuite.ErrAuthenticationFailed)
	_, err = server.Open(rec, nil)
	require.ErrorIs(t, err, cryptosuite.ErrAuthenticationFailed)
}

// ************************************************************************
// Copyright (C) 2022 plgd.dev, s.r.o.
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

package cipher

import (
	"crypto/sha256"
	"hash"

	cryptosuite "github.com/pion/dtls/v4/pkg/crypto/ciphersuite"
	"github.com/pion/dtls/v4/pkg/crypto/clientcertificate"
	"github.com/pion/dtls/v4/pkg/crypto/prf"
)

const (
	// maxPlaintextRecordLen is the maximal length of a DTLS 1.2 plaintext record
	maxPlaintextRecordLen = 1 << 14
	aesBlockLen           = 16
)

// TLSAecdhAes128Sha256V4 implements the TLS_ADH_AES128_SHA256 CipherSuite for pion/dtls v4
type TLSAecdhAes128Sha256V4 struct {
	id           cryptosuite.ID
	capabilities cryptosuite.Capabilities
}

var _ cryptosuite.ConnectionSuite = (*TLSAecdhAes128Sha256V4)(nil)

// NewTLSAecdhAes128Sha256V4 create cipher for pion/dtls v4. By RFC id must be `0xC018` but just works uses 0xff00
func NewTLSAecdhAes128Sha256V4(id cryptosuite.ID) (*TLSAecdhAes128Sha256V4, error) {
	capabilities, err := cryptosuite.NewCBCCapabilities(maxPlaintextRecordLen, sha256.Size, aesBlockLen)
	if err != nil {
		return nil, err
	}
	return &TLSAecdhAes128Sha256V4{
		id:           id,
		capabilities: capabilities,
	}, nil
}

// CertificateType returns what type of certificate this CipherSuite exchanges
func (c *TLSAecdhAes128Sha256V4) CertificateType() clientcertificate.Type {
	return clientcertificate.Type(0)
}

// ID returns the ID of the CipherSuite
func (c *TLSAecdhAes128Sha256V4) ID() cryptosuite.ID {
	return c.id
}

func (c *TLSAecdhAes128Sha256V4) KeyExchangeAlgorithm() cryptosuite.KeyExchangeAlgorithm {
	return cryptosuite.KeyExchangeAlgorithmEcdhe
}

func (c *TLSAecdhAes128Sha256V4) ECC() bool {
	return true
}

func (c *TLSAecdhAes128Sha256V4) String() string {
	return "AECDH-AES128-SHA256"
}

// HashFunc returns the hashing func for this CipherSuite
func (c *TLSAecdhAes128Sha256V4) HashFunc() func() hash.Hash {
	return sha256.New
}

// AuthenticationType controls what authentication method is using during the handshake
func (c *TLSAecdhAes128Sha256V4) AuthenticationType() cryptosuite.AuthenticationType {
	return cryptosuite.AuthenticationTypeAnonymous
}

// Capabilities returns the record protection metadata of the CipherSuite: DTLS 1.2 AES-128-CBC with HMAC-SHA256
func (c *TLSAecdhAes128Sha256V4) Capabilities() cryptosuite.Capabilities {
	return c.capabilities
}

// NewConnectionProtection derives the record protection of a connection from its keying material
func (c *TLSAecdhAes128Sha256V4) NewConnectionProtection(material cryptosuite.KeyMaterial) (cryptosuite.Protection, error) {
	keys, err := prf.GenerateEncryptionKeys(material.MasterSecret(), material.ClientRandom(), material.ServerRandom(), prfMacLen, prfKeyLen, prfIvLen, c.HashFunc())
	if err != nil {
		return nil, err
	}
	switch material.Role() {
	case cryptosuite.EndpointRoleClient:
		return newCBC(keys.ClientWriteKey, keys.ClientWriteIV, keys.ClientMACKey, keys.ServerWriteKey, keys.ServerWriteIV, keys.ServerMACKey, sha256.New)
	case cryptosuite.EndpointRoleServer:
		return newCBC(keys.ServerWriteKey, keys.ServerWriteIV, keys.ServerMACKey, keys.ClientWriteKey, keys.ClientWriteIV, keys.ClientMACKey, sha256.New)
	default:
		return nil, cryptosuite.ErrInvalidCapabilities
	}
}

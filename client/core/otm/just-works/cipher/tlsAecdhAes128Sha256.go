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
	"errors"
	"fmt"
	"hash"
	"sync/atomic"

	"github.com/pion/dtls/v3"
	"github.com/pion/dtls/v3/pkg/crypto/ciphersuite"
	"github.com/pion/dtls/v3/pkg/crypto/clientcertificate"
	"github.com/pion/dtls/v3/pkg/crypto/prf"
	"github.com/pion/dtls/v3/pkg/protocol/recordlayer"
)

const (
	prfMacLen = 32
	prfKeyLen = 16
	prfIvLen  = 16
)

var ErrCipherSuiteNotReady = errors.New("CipherSuite is not ready")

// TLSAecdhAes128Sha256 implements the TLS_ADH_AES128_SHA256 CipherSuite for pion/dtls v3
//
// Deprecated: pion/dtls v3 support will be removed in a future major version; use TLSAecdhAes128Sha256V4.
type TLSAecdhAes128Sha256 struct {
	cbc atomic.Value // *cryptoCBC
	id  dtls.CipherSuiteID
}

// NewTLSAecdhAes128Sha256 create cipher for pion/dtls v3. By RFC id must be `0xC018` but just works uses 0xff00
//
// Deprecated: pion/dtls v3 support will be removed in a future major version; use NewTLSAecdhAes128Sha256V4.
func NewTLSAecdhAes128Sha256(id dtls.CipherSuiteID) *TLSAecdhAes128Sha256 {
	return &TLSAecdhAes128Sha256{
		id: id,
	}
}

// CertificateType returns what type of certificate this CipherSuite exchanges
func (c *TLSAecdhAes128Sha256) CertificateType() clientcertificate.Type {
	return clientcertificate.Type(0)
}

// ID returns the ID of the CipherSuite
func (c *TLSAecdhAes128Sha256) ID() dtls.CipherSuiteID {
	return c.id
}

func (c *TLSAecdhAes128Sha256) KeyExchangeAlgorithm() dtls.CipherSuiteKeyExchangeAlgorithm {
	return dtls.CipherSuiteKeyExchangeAlgorithmEcdhe
}

func (c *TLSAecdhAes128Sha256) ECC() bool {
	return true
}

func (c *TLSAecdhAes128Sha256) String() string {
	return "AECDH-AES128-SHA256"
}

// HashFunc returns the hashing func for this CipherSuite
func (c *TLSAecdhAes128Sha256) HashFunc() func() hash.Hash {
	return sha256.New
}

// AuthenticationType controls what authentication method is using during the handshake
func (c *TLSAecdhAes128Sha256) AuthenticationType() dtls.CipherSuiteAuthenticationType {
	return dtls.CipherSuiteAuthenticationTypeAnonymous
}

// IsInitialized returns if the CipherSuite has keying material and can
// encrypt/decrypt packets
func (c *TLSAecdhAes128Sha256) IsInitialized() bool {
	return c.cbc.Load() != nil
}

// Init initializes the internal Cipher with keying material
func (c *TLSAecdhAes128Sha256) Init(masterSecret, clientRandom, serverRandom []byte, isClient bool) error {
	keys, err := prf.GenerateEncryptionKeys(masterSecret, clientRandom, serverRandom, prfMacLen, prfKeyLen, prfIvLen, c.HashFunc())
	if err != nil {
		return err
	}

	var cbc *ciphersuite.CBC
	if isClient {
		cbc, err = ciphersuite.NewCBC(
			keys.ClientWriteKey, keys.ClientWriteIV, keys.ClientMACKey,
			keys.ServerWriteKey, keys.ServerWriteIV, keys.ServerMACKey,
			sha256.New,
		)
	} else {
		cbc, err = ciphersuite.NewCBC(
			keys.ServerWriteKey, keys.ServerWriteIV, keys.ServerMACKey,
			keys.ClientWriteKey, keys.ClientWriteIV, keys.ClientMACKey,
			sha256.New,
		)
	}
	c.cbc.Store(cbc)

	return err
}

// Encrypt encrypts a single TLS RecordLayer
func (c *TLSAecdhAes128Sha256) Encrypt(pkt *recordlayer.RecordLayer, raw []byte) ([]byte, error) {
	cbc := c.cbc.Load()
	if cbc == nil {
		return nil, fmt.Errorf("unable to encrypt: %w", ErrCipherSuiteNotReady)
	}

	return cbc.(*ciphersuite.CBC).Encrypt(pkt, raw) //nolint:forcetypeassert
}

// Decrypt decrypts a single TLS RecordLayer
func (c *TLSAecdhAes128Sha256) Decrypt(h recordlayer.Header, raw []byte) ([]byte, error) {
	cbc := c.cbc.Load()
	if cbc == nil {
		return nil, fmt.Errorf("unable to decrypt: %w", ErrCipherSuiteNotReady)
	}

	return cbc.(*ciphersuite.CBC).Decrypt(h, raw) //nolint:forcetypeassert
}

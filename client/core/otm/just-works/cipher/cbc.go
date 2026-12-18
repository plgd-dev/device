// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

// The CBC record protection below is copied from the internal ciphersuite
// package of github.com/pion/dtls/v4 (internal/ciphersuite/record_protection12.go),
// which does not export it. Keep it in sync with pion/dtls when it changes.
//
// The MIT License (MIT)
//
// Copyright (c) 2026 The Pion community <https://pion.ly>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package cipher

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/subtle"
	"errors"

	cryptosuite "github.com/pion/dtls/v4/pkg/crypto/ciphersuite"
	"github.com/pion/dtls/v4/pkg/crypto/prf"
)

var (
	errInvalidHashAlgorithm = errors.New("invalid hash algorithm")
	errLengthMismatch       = errors.New("data length mismatch")
	errFailedToCast         = errors.New("failed to cast")
)

type cbcMode interface {
	cipher.BlockMode
	SetIV([]byte)
}

// cbcProtection is the MAC-then-encrypt record protection of the DTLS 1.2 CBC
// cipher suites (RFC 5246, section 6.2.3.2).
type cbcProtection struct {
	writeCBC, readCBC cbcMode
	writeMAC, readMAC []byte
	hashFunc          prf.HashFunc
}

func newCBC(localKey, localIV, localMAC, remoteKey, remoteIV, remoteMAC []byte, hashFunc prf.HashFunc) (cryptosuite.Protection, error) {
	if hashFunc == nil || hashFunc() == nil {
		return nil, errInvalidHashAlgorithm
	}

	writeBlock, err := aes.NewCipher(bytes.Clone(localKey))
	if err != nil {
		return nil, err
	}
	readBlock, err := aes.NewCipher(bytes.Clone(remoteKey))
	if err != nil {
		return nil, err
	}
	if len(localIV) != writeBlock.BlockSize() || len(remoteIV) != readBlock.BlockSize() {
		return nil, errLengthMismatch
	}

	writeCBC, ok := cipher.NewCBCEncrypter(writeBlock, bytes.Clone(localIV)).(cbcMode) // NOSONAR: the OCF just works cipher suite is CBC; records are authenticated by HMAC, checked in constant time
	if !ok {
		return nil, errFailedToCast
	}
	readCBC, ok := cipher.NewCBCDecrypter(readBlock, bytes.Clone(remoteIV)).(cbcMode) // NOSONAR: the OCF just works cipher suite is CBC; records are authenticated by HMAC, checked in constant time
	if !ok {
		return nil, errFailedToCast
	}

	return &cbcProtection{writeCBC: writeCBC, readCBC: readCBC, writeMAC: bytes.Clone(localMAC), readMAC: bytes.Clone(remoteMAC), hashFunc: hashFunc}, nil
}

func (c *cbcProtection) Seal(record cryptosuite.Record, plaintext []byte) ([]byte, error) {
	blockSize := c.writeCBC.BlockSize()
	payload := make([]byte, len(plaintext), len(plaintext)+c.hashFunc().Size()+blockSize)
	copy(payload, plaintext)

	mac, err := recordMAC(record, payload, nil, c.writeMAC, c.hashFunc)
	if err != nil {
		return nil, err
	}
	payload = append(payload, mac...)

	padding := make([]byte, blockSize-len(payload)%blockSize)
	for i := range padding {
		padding[i] = byte(len(padding) - 1) //nolint:gosec
	}
	payload = append(payload, padding...)

	iv := make([]byte, blockSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	c.writeCBC.SetIV(iv)
	c.writeCBC.CryptBlocks(payload, payload)

	protected := make([]byte, len(iv)+len(payload))
	copy(protected, iv)
	copy(protected[len(iv):], payload)

	return protected, nil
}

// Open checks the padding and the MAC in constant time, so that a record with
// a bad padding cannot be told from a record with a bad MAC.
func (c *cbcProtection) Open(record cryptosuite.Record, protected []byte) ([]byte, error) {
	blockSize := c.readCBC.BlockSize()
	mac := c.hashFunc()
	if len(protected)%blockSize != 0 || len(protected) < blockSize+max(mac.Size()+1, blockSize) {
		return nil, cryptosuite.ErrAuthenticationFailed
	}

	c.readCBC.SetIV(protected[:blockSize])
	body := bytes.Clone(protected[blockSize:])
	c.readCBC.CryptBlocks(body, body)

	paddingLen, paddingGood := examinePadding(body)
	macSize := mac.Size()
	macSpaceGood := subtle.ConstantTimeLessOrEq(paddingLen, len(body)-macSize)
	paddingAndSpaceGood := int(paddingGood&1) & macSpaceGood
	paddingLen = subtle.ConstantTimeSelect(paddingAndSpaceGood, paddingLen, 1)

	dataEnd := len(body) - macSize - paddingLen
	expectedMAC := body[dataEnd : dataEnd+macSize]
	actualMAC, err := recordMAC(
		record, body[:dataEnd], body[dataEnd+macSize:], c.readMAC, c.hashFunc,
	)
	macGood := subtle.ConstantTimeCompare(actualMAC, expectedMAC)
	macAndPaddingGood := macGood & paddingAndSpaceGood
	if err != nil || macAndPaddingGood != 1 {
		return nil, cryptosuite.ErrAuthenticationFailed
	}

	return body[:dataEnd], nil
}

func recordMAC(
	record cryptosuite.Record,
	payload, extra, key []byte,
	hashFunc prf.HashFunc,
) ([]byte, error) {
	additionalData, err := record.AuthenticationData(len(payload))
	if err != nil {
		return nil, err
	}
	mac := hmac.New(hashFunc, key)
	if _, err = mac.Write(additionalData); err != nil {
		return nil, err
	}
	if _, err = mac.Write(payload); err != nil {
		return nil, err
	}
	digest := mac.Sum(nil)
	// hash the padding too, so that the time spent does not depend on its length
	if len(extra) != 0 {
		if _, err = mac.Write(extra); err != nil {
			return nil, err
		}
	}

	return digest, nil
}

// examinePadding returns, in constant time, the length of the padding to
// remove and whether the padding is valid (good is 255) or not (good is 0).
func examinePadding(payload []byte) (toRemove int, good byte) {
	if len(payload) == 0 {
		return 0, 0
	}

	paddingLen := payload[len(payload)-1]
	t := uint(len(payload)-1) - uint(paddingLen)
	good = byte(int32(^t) >> 31) //nolint:gosec

	for i := range min(256, len(payload)) {
		t = uint(paddingLen) - uint(i)
		mask := byte(int32(^t) >> 31) //nolint:gosec
		b := payload[len(payload)-1-i]
		good &^= mask&paddingLen ^ mask&b
	}

	good &= good << 4
	good &= good << 2
	good &= good << 1
	good = uint8(int8(good) >> 7) //nolint:gosec
	paddingLen &= good

	return int(paddingLen) + 1, good
}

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

package coap_test

import (
	"crypto/ecdsa"
	"crypto/x509"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/plgd-dev/device/v2/pkg/net/coap"
	"github.com/plgd-dev/device/v2/pkg/security/generateCertificate"
	pkgX509 "github.com/plgd-dev/device/v2/pkg/security/x509"
	"github.com/stretchr/testify/require"
)

func generateRootCA(t *testing.T, cfg generateCertificate.Configuration) ([]*x509.Certificate, *ecdsa.PrivateKey) {
	key, err := cfg.GenerateKey()
	require.NoError(t, err)
	pem, err := generateCertificate.GenerateRootCA(cfg, key)
	require.NoError(t, err)
	certs, err := pkgX509.ParsePemCertificates(pem)
	require.NoError(t, err)
	return certs, key
}

func TestVerifyIdentityCertificate(t *testing.T) {
	cfg := generateCertificate.Configuration{
		ValidFor: time.Minute,
	}
	rootCA, rootCAKey := generateRootCA(t, cfg)

	key, err := cfg.GenerateKey()
	require.NoError(t, err)
	id := uuid.New().String()
	certPem, err := generateCertificate.GenerateIdentityCert(cfg, id, key, rootCA, rootCAKey)
	require.NoError(t, err)
	cert, err := pkgX509.ParsePemCertificates(certPem)
	require.NoError(t, err)

	err = coap.VerifyIdentityCertificate(cert[0])
	require.NoError(t, err)
}

func TestVerifyCloudCertificate(t *testing.T) {
	cfg := generateCertificate.Configuration{
		ValidFor: time.Minute,
	}
	rootCA, rootCAKey := generateRootCA(t, cfg)

	key, err := cfg.GenerateKey()
	require.NoError(t, err)
	cloudID := uuid.New()
	certPem, err := generateCertificate.GenerateIdentityCert(cfg, cloudID.String(), key, rootCA, rootCAKey)
	require.NoError(t, err)
	cert, err := pkgX509.ParsePemCertificates(certPem)
	require.NoError(t, err)

	err = coap.VerifyCloudCertificate(cert[0], cloudID)
	require.NoError(t, err)
}

func TestNewVerifyPeerCertificate(t *testing.T) {
	cfg := generateCertificate.Configuration{
		ValidFor: time.Minute,
	}
	rootCA, rootCAKey := generateRootCA(t, cfg)
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(rootCA[0])
	otherRootCA, _ := generateRootCA(t, cfg)
	otherRootCAs := x509.NewCertPool()
	otherRootCAs.AddCert(otherRootCA[0])

	key, err := cfg.GenerateKey()
	require.NoError(t, err)
	id := uuid.New()
	certPem, err := generateCertificate.GenerateIdentityCert(cfg, id.String(), key, rootCA, rootCAKey)
	require.NoError(t, err)
	cert, err := pkgX509.ParsePemCertificates(certPem)
	require.NoError(t, err)
	rawCerts := [][]byte{cert[0].Raw}

	errRejected := errors.New("rejected")
	tests := []struct {
		name      string
		rootCAs   *x509.CertPool
		verify    func(*x509.Certificate) error
		raw       [][]byte
		wantErr   bool
		wantErrIs error
	}{
		{name: "valid chain", rootCAs: rootCAs, raw: rawCerts},
		{name: "valid chain and identity", rootCAs: rootCAs, verify: coap.VerifyIdentityCertificate, raw: rawCerts},
		{name: "rejected by the peer verifier", rootCAs: rootCAs, verify: func(*x509.Certificate) error { return errRejected }, raw: rawCerts, wantErr: true, wantErrIs: errRejected},
		{name: "rejected by another cloud ID", rootCAs: rootCAs, verify: func(c *x509.Certificate) error { return coap.VerifyCloudCertificate(c, uuid.New()) }, raw: rawCerts, wantErr: true},
		{name: "unknown root", rootCAs: otherRootCAs, raw: rawCerts, wantErr: true},
		{name: "empty chain", rootCAs: rootCAs, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := coap.NewVerifyPeerCertificate(tt.rootCAs, tt.verify)(tt.raw, nil)
			if !tt.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tt.wantErrIs != nil {
				require.ErrorIs(t, err, tt.wantErrIs)
			}
		})
	}
}

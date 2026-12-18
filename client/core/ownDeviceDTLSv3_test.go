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

package core_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"testing"
	"time"

	"github.com/plgd-dev/device/v2/client/core"
	"github.com/plgd-dev/device/v2/client/core/otm"
	justworks "github.com/plgd-dev/device/v2/client/core/otm/just-works"
	"github.com/plgd-dev/device/v2/client/core/otm/manufacturer"
	"github.com/plgd-dev/device/v2/pkg/net/coap"
	pkgX509 "github.com/plgd-dev/device/v2/pkg/security/x509"
	"github.com/plgd-dev/device/v2/test"
	"github.com/stretchr/testify/require"
)

// newTestSecureClientDTLSv3 creates a client whose DTLS dialers take the deprecated pion/dtls v3 configuration.
func newTestSecureClientDTLSv3(t *testing.T) *Client {
	t.Helper()
	cert := test.GenerateIdentityCert(CertIdentity)
	mfgCert, err := tls.X509KeyPair(test.MfgCert, test.MfgKey)
	require.NoError(t, err)
	mfgCa, err := pkgX509.ParsePemCertificates(test.RootCACrt)
	require.NoError(t, err)
	identityIntermediateCA, err := pkgX509.ParsePemCertificates(test.IdentityIntermediateCA)
	require.NoError(t, err)

	mfgOtm := manufacturer.NewClient(mfgCert, mfgCa, manufacturer.WithDialDTLS(coap.DialUDPSecure))
	justWorksOtm := justworks.NewClient(justworks.WithDialDTLS(coap.DialUDPSecure))
	c := core.NewClient(
		core.WithDialDTLS(coap.DialUDPSecure),
		core.WithTLS(&core.TLSConfig{
			GetCertificate: func() (tls.Certificate, error) {
				return cert, nil
			},
			GetCertificateAuthorities: func() ([]*x509.Certificate, error) {
				return identityIntermediateCA, nil
			},
		}),
	)
	return &Client{Client: c, mfgOtm: mfgOtm, justWorksOtm: justWorksOtm}
}

func TestClientOwnDeviceDTLSv3(t *testing.T) {
	c := newTestSecureClientDTLSv3(t)
	defer func() {
		errC := c.Close()
		require.NoError(t, errC)
	}()
	signer, err := test.NewTestSigner()
	require.NoError(t, err)

	tests := []struct {
		name string
		otm  otm.Client
	}{
		{name: "manufacturer", otm: c.mfgOtm},
		{name: "justWorks", otm: c.justWorksOtm},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			deviceID := test.MustFindDeviceByName(test.DevsimName)
			dev, err := c.GetDeviceByMulticast(ctx, deviceID, core.DefaultDiscoveryConfiguration())
			require.NoError(t, err)
			defer func() {
				errC := dev.Close(ctx)
				require.NoError(t, errC)
			}()
			eps := dev.GetEndpoints()
			links, err := dev.GetResourceLinks(ctx, eps)
			require.NoError(t, err)

			err = dev.Own(ctx, links, []otm.Client{tt.otm}, core.WithSetupCertificates(signer.Sign))
			require.NoError(t, err)
			// the owned device is accessed over DTLS with the identity certificate
			links, err = dev.GetResourceLinks(ctx, eps)
			require.NoError(t, err)
			err = dev.Disown(ctx, links)
			require.NoError(t, err)
		})
	}
}

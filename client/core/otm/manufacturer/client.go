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

package manufacturer

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"

	piondtlsv3 "github.com/pion/dtls/v3"
	piondtls "github.com/pion/dtls/v4"
	cryptosuite "github.com/pion/dtls/v4/pkg/crypto/ciphersuite"
	"github.com/plgd-dev/device/v2/pkg/net/coap"
	"github.com/plgd-dev/device/v2/schema"
	"github.com/plgd-dev/device/v2/schema/doxm"
	coapDtls "github.com/plgd-dev/go-coap/v3/dtls"
	"github.com/plgd-dev/go-coap/v3/tcp"
	"github.com/plgd-dev/go-coap/v3/udp"
	kitNet "github.com/plgd-dev/kit/v2/net"
)

type (
	// DialDTLS dials a DTLS connection with a pion/dtls v3 configuration.
	//
	// Deprecated: pion/dtls v3 support will be removed in a future major version; use DialDTLSv4.
	DialDTLS = func(ctx context.Context, addr string, dtlsCfg *piondtlsv3.Config, opts ...udp.Option) (*coap.ClientCloseHandler, error)
	// DialDTLSv4 dials a DTLS connection with pion/dtls v4.
	DialDTLSv4 = func(ctx context.Context, addr string, dtlsCfg coapDtls.DTLSv4ClientOptions, opts ...udp.Option) (*coap.ClientCloseHandler, error)
	DialTLS    = func(ctx context.Context, addr string, tlsCfg *tls.Config, opts ...tcp.Option) (*coap.ClientCloseHandler, error)
)

type Client struct {
	manufacturerCertificate tls.Certificate
	manufacturerCA          []*x509.Certificate
	dialDTLS                DialDTLS
	dialDTLSv4              DialDTLSv4
	dialTLS                 DialTLS
}

type OptionFunc func(Client) Client

// WithDialDTLS sets the DTLS dialer that takes a pion/dtls v3 configuration. It replaces a dialer set by
// WithDialDTLSv4; the option given last wins.
//
// Deprecated: pion/dtls v3 support will be removed in a future major version; use WithDialDTLSv4.
func WithDialDTLS(dial DialDTLS) OptionFunc {
	return func(cfg Client) Client {
		if dial != nil {
			cfg.dialDTLS = dial
			cfg.dialDTLSv4 = nil
		}
		return cfg
	}
}

// WithDialDTLSv4 sets the DTLS dialer that uses pion/dtls v4. It replaces a dialer set by WithDialDTLS;
// the option given last wins.
func WithDialDTLSv4(dial DialDTLSv4) OptionFunc {
	return func(cfg Client) Client {
		if dial != nil {
			cfg.dialDTLSv4 = dial
			cfg.dialDTLS = nil
		}
		return cfg
	}
}

func WithDialTLS(dial DialTLS) OptionFunc {
	return func(cfg Client) Client {
		if dial != nil {
			cfg.dialTLS = dial
		}
		return cfg
	}
}

func NewClient(
	manufacturerCertificate tls.Certificate,
	manufacturerCA []*x509.Certificate,
	opts ...OptionFunc,
) *Client {
	c := Client{
		manufacturerCertificate: manufacturerCertificate,
		manufacturerCA:          manufacturerCA,
		dialDTLSv4:              coap.DialUDPSecureV4,
		dialTLS:                 coap.DialTCPSecure,
	}
	for _, o := range opts {
		c = o(c)
	}
	return &c
}

func (*Client) Type() doxm.OwnerTransferMethod {
	return doxm.ManufacturerCertificate
}

func (c *Client) Dial(ctx context.Context, addr kitNet.Addr) (*coap.ClientCloseHandler, error) {
	switch schema.Scheme(addr.GetScheme()) {
	case schema.UDPSecureScheme:
		rootCAs := x509.NewCertPool()
		for _, ca := range c.manufacturerCA {
			rootCAs.AddCert(ca)
		}

		verify := coap.NewVerifyPeerCertificate(rootCAs, func(*x509.Certificate) error { return nil })
		if c.dialDTLSv4 == nil && c.dialDTLS != nil {
			tlsConfig := piondtlsv3.Config{
				InsecureSkipVerify:    true,
				CipherSuites:          []piondtlsv3.CipherSuiteID{piondtlsv3.TLS_ECDHE_ECDSA_WITH_AES_128_CCM_8, piondtlsv3.TLS_ECDHE_ECDSA_WITH_AES_128_CCM},
				Certificates:          []tls.Certificate{c.manufacturerCertificate},
				VerifyPeerCertificate: verify,
			}
			return c.dialDTLS(ctx, addr.String(), &tlsConfig)
		}
		// the device is identified by the UUID in the Common Name of its certificate, not by a host name
		dtlsCfg := coapDtls.NewDTLSv4ClientOptions(
			piondtls.WithInsecureSkipVerify(true),
			piondtls.WithCipherSuites(cryptosuite.TLS_ECDHE_ECDSA_WITH_AES_128_CCM_8, cryptosuite.TLS_ECDHE_ECDSA_WITH_AES_128_CCM),
			piondtls.WithCertificates(c.manufacturerCertificate),
			piondtls.WithVerifyPeerCertificate(verify),
		).WithoutHostnameVerification()
		return c.dialDTLSv4(ctx, addr.String(), dtlsCfg)
	case schema.TCPSecureScheme:
		rootCAs := x509.NewCertPool()
		for _, ca := range c.manufacturerCA {
			rootCAs.AddCert(ca)
		}
		tlsConfig := tls.Config{
			InsecureSkipVerify:    true, //nolint:gosec
			Certificates:          []tls.Certificate{c.manufacturerCertificate},
			VerifyPeerCertificate: coap.NewVerifyPeerCertificate(rootCAs, func(*x509.Certificate) error { return nil }),
			// VerifyPeerCertificate does not run for resumed sessions
			SessionTicketsDisabled: true,
		}
		return c.dialTLS(ctx, addr.String(), &tlsConfig)
	}
	return nil, fmt.Errorf("cannot dial to url %v: scheme %v not supported", addr.URL(), addr.GetScheme())
}

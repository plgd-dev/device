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

package justworks

import (
	"context"
	"fmt"

	piondtls "github.com/pion/dtls/v4"
	cryptosuite "github.com/pion/dtls/v4/pkg/crypto/ciphersuite"
	"github.com/plgd-dev/device/v2/client/core/otm/just-works/cipher"
	"github.com/plgd-dev/device/v2/pkg/net/coap"
	"github.com/plgd-dev/device/v2/schema"
	"github.com/plgd-dev/device/v2/schema/doxm"
	coapDtls "github.com/plgd-dev/go-coap/v3/dtls"
	"github.com/plgd-dev/go-coap/v3/udp"
	kitNet "github.com/plgd-dev/kit/v2/net"
)

// justWorksCipherSuiteID is the anonymous cipher suite of the just works ownership transfer method.
// By RFC 4492 it would be TLS_ECDH_anon_WITH_AES_128_CBC_SHA256, but OCF uses the private value 0xff00.
const justWorksCipherSuiteID = cryptosuite.ID(0xff00)

type Client struct {
	dialDTLS DialDTLS
}

type DialDTLS = func(ctx context.Context, addr string, dtlsCfg coapDtls.DTLSv4ClientOptions, opts ...udp.Option) (*coap.ClientCloseHandler, error)

type OptionFunc func(Client) Client

func WithDialDTLS(dial DialDTLS) OptionFunc {
	return func(cfg Client) Client {
		if dial != nil {
			cfg.dialDTLS = dial
		}
		return cfg
	}
}

func NewClient(opts ...OptionFunc) *Client {
	c := Client{
		dialDTLS: coap.DialUDPSecure,
	}
	for _, o := range opts {
		c = o(c)
	}
	return &c
}

func (*Client) Type() doxm.OwnerTransferMethod {
	return doxm.JustWorks
}

func (c *Client) Dial(ctx context.Context, addr kitNet.Addr) (*coap.ClientCloseHandler, error) {
	if schema.Scheme(addr.GetScheme()) == schema.UDPSecureScheme {
		anonSuite, err := cipher.NewTLSAecdhAes128Sha256(justWorksCipherSuiteID)
		if err != nil {
			return nil, fmt.Errorf("cannot create just works cipher suite: %w", err)
		}
		// the custom cipher suites are offered ahead of the default ones; a device in the just works
		// ownership transfer method negotiates only the anonymous one
		dtlsCfg := coapDtls.NewDTLSv4ClientOptions(
			piondtls.WithCustomCipherSuites(func() []cryptosuite.Suite {
				return []cryptosuite.Suite{anonSuite}
			}),
		).WithoutHostnameVerification()
		return c.dialDTLS(ctx, addr.String(), dtlsCfg)
	}
	return nil, fmt.Errorf("cannot dial to url %v: scheme %v not supported", addr.URL(), addr.GetScheme())
}

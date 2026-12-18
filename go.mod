module github.com/plgd-dev/device/v2

go 1.26.0

// use export GOTOOLCHAIN=go1.26.0 before calling go mod tidy to avoid tidy adding
// the toolchain directive with your local go version

require (
	github.com/fredbi/uri v1.1.1
	github.com/fxamacker/cbor/v2 v2.10.0
	github.com/go-json-experiment/json v1.27.2
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/google/uuid v1.6.0
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.4
	github.com/jessevdk/go-flags v1.6.1
	github.com/karrick/tparse/v2 v2.8.2
	github.com/pion/dtls/v4 v4.0.3
	github.com/pion/logging v0.2.4
	github.com/plgd-dev/go-coap/v3 v3.9.3-0.20261218111421-66ac4b058392
	github.com/plgd-dev/kit/v2 v2.0.0-20211006190727-057b33161b90
	github.com/stretchr/testify v1.12.1
	github.com/ugorji/go/codec v1.3.2
	github.com/web-of-things-open-source/thingdescription-go v0.0.0-20250521114616-3895cda67f5d
	golang.org/x/exp v0.0.0-20261214193729-c46b427933ef
	golang.org/x/sync v0.25.0
	google.golang.org/grpc v1.86.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/dsnet/golib/memfile v1.0.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/pion/dtls/v3 v3.1.16 // indirect
	github.com/pion/transport/v5 v5.1.7 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261214173527-5f09e1c32006 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

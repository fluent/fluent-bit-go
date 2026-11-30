module fluent-bit-go/e2e/fixtures/out_multiinstance

go 1.22

require github.com/fluent/fluent-bit-go v0.0.0

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/ugorji/go/codec v1.1.7 // indirect
)

replace github.com/fluent/fluent-bit-go => ../../..

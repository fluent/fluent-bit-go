package main

import (
	"C"
	"fmt"
	"unsafe"

	"github.com/fluent/fluent-bit-go/output"
)

//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	return output.FLBPluginRegisterWithOptions(def,
		output.WithName("out_configmap"),
		output.WithDescription("e2e configmap output plugin"),
		output.WithConfigMap([]output.ConfigMap{
			{
				Type:     output.FLB_CONFIG_MAP_STR,
				Name:     "endpoint",
				DefValue: "http://localhost:9200",
				Flags:    0,
				Desc:     "target endpoint URL",
			},
		}),
	)
}

//export FLBPluginInit
func FLBPluginInit(plugin unsafe.Pointer) int {
	endpoint := output.FLBPluginConfigKey(plugin, "endpoint")
	fmt.Printf("[e2e] ENDPOINT=%s\n", endpoint)
	return output.FLB_OK
}

//export FLBPluginFlush
func FLBPluginFlush(data unsafe.Pointer, length C.int, tag *C.char) int {
	dec := output.NewDecoder(data, int(length))
	for {
		ret, _, _ := output.GetRecord(dec)
		if ret != 0 {
			break
		}
	}
	fmt.Println("[e2e] FLUSH_OK")
	return output.FLB_OK
}

//export FLBPluginExit
func FLBPluginExit() int {
	return output.FLB_OK
}

func main() {}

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
		output.WithName("out_basic"),
		output.WithDescription("e2e basic output plugin"),
	)
}

//export FLBPluginInit
func FLBPluginInit(plugin unsafe.Pointer) int {
	param := output.FLBPluginConfigKey(plugin, "param")
	fmt.Printf("[e2e] PARAM=%s\n", param)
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

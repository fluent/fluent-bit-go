package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"time"
	"unsafe"

	"github.com/fluent/fluent-bit-go/input"
)

var (
	configMessage string = "dummy"
)

//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	var pluginConfigSchema = []input.ConfigMap{
		{
			Type:     input.FLB_CONFIG_MAP_STR,
			Name:     "message",
			DefValue: "dummy",
			Desc:     "Example configuration field.",
		},
	}
	return input.FLBPluginRegisterWithOptions(
		def,
		input.WithName("gdummy"),
		input.WithDescription("dummy GO!"),
		input.WithConfigMap(pluginConfigSchema),
	)
}

//export FLBPluginInit
func FLBPluginInit(plugin unsafe.Pointer) int {
	// Example to retrieve an optional configuration parameter.
	configMessage = input.FLBPluginConfigKey(plugin, "message")
	fmt.Printf("[flb-go] message = '%s'\n", configMessage)
	return input.FLB_OK
}

//export FLBPluginInputCallback
func FLBPluginInputCallback(data *unsafe.Pointer, size *C.size_t) int {
	now := time.Now()

	// To handle nanosecond precision on Golang input plugin, you must wrap up
	// time instances with input.FLBTime type.
	flb_time := input.FLBTime{now}
	message := map[string]string{"message": configMessage}
	entry := []interface{}{flb_time, message}

	// Create msgpack encoder and encode the dummy message.
	enc := input.NewEncoder()
	packed, err := enc.Encode(entry)
	if err != nil {
		fmt.Println("Can't convert to msgpack:", message, err)
		return input.FLB_ERROR
	}

	length := len(packed)
	*data = C.CBytes(packed)
	*size = C.size_t(length)
	// We have to wait for some period on Golang input plugin side, until the new
	// records are emitted.
	time.Sleep(1000 * time.Millisecond)

	return input.FLB_OK
}

//export FLBPluginInputCleanupCallback
func FLBPluginInputCleanupCallback(data unsafe.Pointer) int {
	// Some sort of cleaning up resources.

	return input.FLB_OK
}

//export FLBPluginExit
func FLBPluginExit() int {
	return input.FLB_OK
}

func main() {}

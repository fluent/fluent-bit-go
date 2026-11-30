package main

import (
	"C"
	"fmt"
	"log"
	"strconv"
	"time"
	"unsafe"

	"github.com/fluent/fluent-bit-go/output"
)

//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	log.Printf("[multiinstance] Register called")
	var pluginConfigSchema = []output.ConfigMap{
		{
			Type:     output.FLB_CONFIG_MAP_INT,
			Name:     "id",
			DefValue: "0",
			Desc:     "Example configuration field.",
		},
	}
	return output.FLBPluginRegisterWithOptions(
		def,
		output.WithName("multiinstance"),
		output.WithDescription("Testing multiple instances."),
		output.WithConfigMap(pluginConfigSchema),
	)
}

//export FLBPluginInit
func FLBPluginInit(plugin unsafe.Pointer) int {
	// Example to retrieve an optional configuration parameter.
	id, err := strconv.Atoi(output.FLBPluginConfigKey(plugin, "id"))
	if err != nil {
		return output.FLB_ERROR
	}
	log.Printf("[multiinstance] id = %d", id)
	// Set the context to point to any Go variable
	output.FLBPluginSetContext(plugin, id)
	return output.FLB_OK
}

//export FLBPluginFlush
func FLBPluginFlush(data unsafe.Pointer, length C.int, tag *C.char) int {
	log.Print("[multiinstance] Flush called for unknown instance")
	return output.FLB_OK
}

//export FLBPluginFlushCtx
func FLBPluginFlushCtx(ctx, data unsafe.Pointer, length C.int, tag *C.char) int {
	// Type assert context back into the original type for the Go variable.
	id := output.FLBPluginGetContext(ctx).(int)
	log.Printf("[multiinstance] Flush called for id: %d", id)

	// Create msgpack decoder.
	dec := output.NewDecoder(data, int(length))

	// Iterate records, decode it and then print it.
	count := 0
	for {
		// Decode the msgpack record.
		ret, ts, record := output.GetRecord(dec)
		if ret != 0 {
			break
		}

		var timestamp time.Time
		switch t := ts.(type) {
		case output.FLBTime:
			timestamp = ts.(output.FLBTime).Time
		case uint64:
			timestamp = time.Unix(int64(t), 0)
		default:
			fmt.Println("time provided invalid, defaulting to now.")
			timestamp = time.Now()
		}

		// Print record keys and values
		fmt.Printf(
			"[%d] %s: [%s, {",
			count,
			C.GoString(tag),
			timestamp.String(),
		)
		for k, v := range record {
			fmt.Printf("\"%s\": %v, ", k, v)
		}
		fmt.Printf("}\n")
		count++
	}

	return output.FLB_OK
}

//export FLBPluginExit
func FLBPluginExit() int {
	log.Print("[multiinstance] Exit called for unknown instance")
	return output.FLB_OK
}

//export FLBPluginExitCtx
func FLBPluginExitCtx(ctx unsafe.Pointer) int {
	// Type assert context back into the original type for the Go variable.
	id := output.FLBPluginGetContext(ctx).(int)
	log.Printf("[multiinstance] Exit called for id: %d", id)
	return output.FLB_OK
}

//export FLBPluginUnregister
func FLBPluginUnregister(def unsafe.Pointer) {
	log.Print("[multiinstance] Unregister called")
	output.FLBPluginUnregister(def)
}

func main() {}

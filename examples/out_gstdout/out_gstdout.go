package main

import (
	"C"
	"fmt"
	"strconv"
	"time"
	"unsafe"

	"github.com/fluent/fluent-bit-go/output"
)

//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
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
		output.WithName("gstdout"),
		output.WithDescription("Stdout GO!"),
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
	fmt.Printf("[flb-go] id = '%d'\n", id)
	return output.FLB_OK
}

//export FLBPluginFlush
func FLBPluginFlush(data unsafe.Pointer, length C.int, tag *C.char) int {
	var count int
	var ret int
	var ts interface{}
	var record map[interface{}]interface{}

	// Create msgpack decoder.
	dec := output.NewDecoder(data, int(length))

	// Iterate records, decode it and then print it.
	count = 0
	for {
		// Decode the msgpack record.
		ret, ts, record = output.GetRecord(dec)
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
			fmt.Printf("\"%s\": %s, ", k, v)
		}
		fmt.Printf("}\n")
		count++
	}

	return output.FLB_OK
}

//export FLBPluginExit
func FLBPluginExit() int {
	return output.FLB_OK
}

func main() {}

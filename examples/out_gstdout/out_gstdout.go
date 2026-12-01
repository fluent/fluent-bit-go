package main

import (
	"C"
	"fmt"
	"os"
	"strconv"
	"time"
	"unsafe"

	"github.com/fluent/fluent-bit-go/output"
)

var (
	id         int
	outputFile string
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
		{
			Type:     output.FLB_CONFIG_MAP_STR,
			Name:     "output_file",
			DefValue: "",
			Desc:     "Path to write records to. When empty, records are written to stdout.",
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
	outputFile = output.FLBPluginConfigKey(plugin, "output_file")
	fmt.Printf("[flb-go] id = '%d'\n", id)
	fmt.Printf("[flb-go] output_file = '%s'\n", outputFile)
	return output.FLB_OK
}

//export FLBPluginFlush
func FLBPluginFlush(data unsafe.Pointer, length C.int, tag *C.char) int {
	var w *os.File
	if outputFile != "" {
		f, err := os.OpenFile(outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[flb-go] failed to open output file: %v\n", err)
			return output.FLB_ERROR
		}
		defer f.Close()
		w = f
	} else {
		w = os.Stdout
	}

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

		// Print record keys and values.
		fmt.Fprintf(
			w,
			"[%d] %s: [%s, {",
			count,
			C.GoString(tag),
			timestamp.String(),
		)
		for k, v := range record {
			fmt.Fprintf(w, "\"%s\": %s, ", k, v)
		}
		fmt.Fprintf(w, "}\n")
		count++
	}

	return output.FLB_OK
}

//export FLBPluginExit
func FLBPluginExit() int {
	return output.FLB_OK
}

func main() {}

package main

import (
	"C"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
	"unsafe"

	"github.com/fluent/fluent-bit-go/output"
)

type config struct {
	id         int
	outputFile string
}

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
		{
			Type:     output.FLB_CONFIG_MAP_STR,
			Name:     "output_file",
			DefValue: "",
			Desc:     "Path to write records to. When empty, records are written to stdout.",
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
	// Set up the context to point to custom config struct.
	ctx := &config{
		id:         id,
		outputFile: output.FLBPluginConfigKey(plugin, "output_file"),
	}
	output.FLBPluginSetContext(plugin, ctx)
	return output.FLB_OK
}

//export FLBPluginFlush
func FLBPluginFlush(data unsafe.Pointer, length C.int, tag *C.char) int {
	log.Print("[multiinstance] Flush called for unknown instance")
	return output.FLB_OK
}

//export FLBPluginFlushCtx
func FLBPluginFlushCtx(ctx, data unsafe.Pointer, length C.int, tag *C.char) int {
	cfg := output.FLBPluginGetContext(ctx).(*config)
	log.Printf("[multiinstance] Flush called for id: %d", cfg.id)
	log.Printf("[multiinstance] Flush called for output_file: %s", cfg.outputFile)

	var w *os.File
	if cfg.outputFile != "" {
		f, err := os.OpenFile(cfg.outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[multiinstance] failed to open output file: %v\n", err)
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
	log.Print("[multiinstance] Exit called for unknown instance")
	return output.FLB_OK
}

//export FLBPluginExitCtx
func FLBPluginExitCtx(ctx unsafe.Pointer) int {
	cfg := output.FLBPluginGetContext(ctx).(*config)
	log.Printf("[multiinstance] Exit called for id: %d", cfg.id)
	log.Printf("[multiinstance] Exit called for output_file: %s", cfg.outputFile)
	return output.FLB_OK
}

//export FLBPluginUnregister
func FLBPluginUnregister(def unsafe.Pointer) {
	log.Print("[multiinstance] Unregister called")
	output.FLBPluginUnregister(def)
}

func main() {}

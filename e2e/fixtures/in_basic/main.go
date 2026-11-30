package main

import (
	"C"
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/fluent/fluent-bit-go/input"
)

var callCount int32

//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	return input.FLBPluginRegisterWithOptions(def,
		input.WithName("in_basic"),
		input.WithDescription("e2e basic input plugin"),
	)
}

//export FLBPluginInit
func FLBPluginInit(plugin unsafe.Pointer) int {
	fmt.Println("[e2e] INPUT_INIT")
	return input.FLB_OK
}

//export FLBPluginInputCallback
func FLBPluginInputCallback(data *unsafe.Pointer, size *C.size_t) int {
	count := atomic.AddInt32(&callCount, 1)
	if count > 3 {
		return input.FLB_ERROR
	}

	flbTime := input.FLBTime{Time: time.Now()}
	record := map[string]string{"e2e": "pass"}
	entry := []interface{}{flbTime, record}

	enc := input.NewEncoder()
	packed, err := enc.Encode(entry)
	if err != nil {
		fmt.Printf("[e2e] encode error: %v\n", err)
		return input.FLB_ERROR
	}

	length := len(packed)
	*data = C.CBytes(packed)
	*size = C.size_t(length)

	time.Sleep(500 * time.Millisecond)
	return input.FLB_OK
}

//export FLBPluginInputCleanupCallback
func FLBPluginInputCleanupCallback(data unsafe.Pointer) int {
	return input.FLB_OK
}

//export FLBPluginExit
func FLBPluginExit() int {
	return input.FLB_OK
}

func main() {}

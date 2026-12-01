//  Fluent Bit Go!
//  ==============
//  Copyright (C) 2015-2017 Treasure Data Inc.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package output

/*
#include <stdlib.h>
#include "flb_plugin.h"
#include "flb_output.h"
*/
import "C"
import (
	"sync"
	"unsafe"

	"github.com/fluent/fluent-bit-go/plugin"
)

// Deprecated: Use plugin.FLB_ERROR directly.
const FLB_ERROR = plugin.FLB_ERROR

// Deprecated: Use plugin.FLB_OK directly.
const FLB_OK = plugin.FLB_OK

// Deprecated: Use plugin.FLB_RETRY directly.
const FLB_RETRY = plugin.FLB_RETRY

// Deprecated: Use plugin.FLB_PROXY_OUTPUT_PLUGIN directly.
const FLB_PROXY_OUTPUT_PLUGIN = plugin.FLB_PROXY_OUTPUT_PLUGIN

// Deprecated: Use plugin.FLB_PROXY_GOLANG directly.
const FLB_PROXY_GOLANG = plugin.FLB_PROXY_GOLANG

// FLB_OUTPUT_LOGS indicates the plugin handles log records.
const FLB_OUTPUT_LOGS = C.FLB_OUTPUT_LOGS

// FLB_OUTPUT_METRICS indicates the plugin handles metric records.
const FLB_OUTPUT_METRICS = C.FLB_OUTPUT_METRICS

// FLB_OUTPUT_TRACES indicates the plugin handles trace records.
const FLB_OUTPUT_TRACES = C.FLB_OUTPUT_TRACES

// Deprecated: Use plugin.FLB_CONFIG_MAP_STR directly.
const FLB_CONFIG_MAP_STR = plugin.FLB_CONFIG_MAP_STR

// Deprecated: Use plugin.FLB_CONFIG_MAP_STR_PREFIX directly.
const FLB_CONFIG_MAP_STR_PREFIX = plugin.FLB_CONFIG_MAP_STR_PREFIX

// Deprecated: Use plugin.FLB_CONFIG_MAP_INT directly.
const FLB_CONFIG_MAP_INT = plugin.FLB_CONFIG_MAP_INT

// Deprecated: Use plugin.FLB_CONFIG_MAP_BOOL directly.
const FLB_CONFIG_MAP_BOOL = plugin.FLB_CONFIG_MAP_BOOL

// Deprecated: Use plugin.FLB_CONFIG_MAP_DOUBLE directly.
const FLB_CONFIG_MAP_DOUBLE = plugin.FLB_CONFIG_MAP_DOUBLE

// Deprecated: Use plugin.FLB_CONFIG_MAP_SIZE directly.
const FLB_CONFIG_MAP_SIZE = plugin.FLB_CONFIG_MAP_SIZE

// Deprecated: Use plugin.FLB_CONFIG_MAP_TIME directly.
const FLB_CONFIG_MAP_TIME = plugin.FLB_CONFIG_MAP_TIME

// Deprecated: Use plugin.FLB_CONFIG_MAP_DEPRECATED directly.
const FLB_CONFIG_MAP_DEPRECATED = plugin.FLB_CONFIG_MAP_DEPRECATED

// Deprecated: Use plugin.FLB_CONFIG_MAP_CLIST directly.
const FLB_CONFIG_MAP_CLIST = plugin.FLB_CONFIG_MAP_CLIST

// Deprecated: Use plugin.FLB_CONFIG_MAP_CLIST_1 directly.
const FLB_CONFIG_MAP_CLIST_1 = plugin.FLB_CONFIG_MAP_CLIST_1

// Deprecated: Use plugin.FLB_CONFIG_MAP_CLIST_2 directly.
const FLB_CONFIG_MAP_CLIST_2 = plugin.FLB_CONFIG_MAP_CLIST_2

// Deprecated: Use plugin.FLB_CONFIG_MAP_CLIST_3 directly.
const FLB_CONFIG_MAP_CLIST_3 = plugin.FLB_CONFIG_MAP_CLIST_3

// Deprecated: Use plugin.FLB_CONFIG_MAP_CLIST_4 directly.
const FLB_CONFIG_MAP_CLIST_4 = plugin.FLB_CONFIG_MAP_CLIST_4

// Deprecated: Use plugin.FLB_CONFIG_MAP_SLIST directly.
const FLB_CONFIG_MAP_SLIST = plugin.FLB_CONFIG_MAP_SLIST

// Deprecated: Use plugin.FLB_CONFIG_MAP_SLIST_1 directly.
const FLB_CONFIG_MAP_SLIST_1 = plugin.FLB_CONFIG_MAP_SLIST_1

// Deprecated: Use plugin.FLB_CONFIG_MAP_SLIST_2 directly.
const FLB_CONFIG_MAP_SLIST_2 = plugin.FLB_CONFIG_MAP_SLIST_2

// Deprecated: Use plugin.FLB_CONFIG_MAP_SLIST_3 directly.
const FLB_CONFIG_MAP_SLIST_3 = plugin.FLB_CONFIG_MAP_SLIST_3

// Deprecated: Use plugin.FLB_CONFIG_MAP_SLIST_4 directly.
const FLB_CONFIG_MAP_SLIST_4 = plugin.FLB_CONFIG_MAP_SLIST_4

// Deprecated: Use plugin.FLB_CONFIG_MAP_VARIANT directly.
const FLB_CONFIG_MAP_VARIANT = plugin.FLB_CONFIG_MAP_VARIANT

// Deprecated: Use plugin.FLB_CONFIG_MAP_MULT directly.
const FLB_CONFIG_MAP_MULT = plugin.FLB_CONFIG_MAP_MULT

// Deprecated: Use plugin.FLB_CONFIG_MAP_DYNAMIC_ENV directly.
const FLB_CONFIG_MAP_DYNAMIC_ENV = plugin.FLB_CONFIG_MAP_DYNAMIC_ENV

// Local type to define a plugin definition.
type FLBPluginProxyDef C.struct_flb_plugin_proxy_def
type FLBOutPlugin C.struct_flbgo_output_plugin

// Deprecated: Use plugin.ConfigMap directly.
type ConfigMap = plugin.ConfigMap

// Deprecated: Use plugin.Option directly.
type Option = plugin.Option

// Deprecated: Use plugin.WithName directly.
var WithName = plugin.WithName

// Deprecated: Use plugin.WithDescription directly.
var WithDescription = plugin.WithDescription

// Deprecated: Use plugin.WithEventType directly.
var WithEventType = plugin.WithEventType

// Deprecated: Use plugin.WithConfigMap directly.
var WithConfigMap = plugin.WithConfigMap

// Deprecated: Use FLBPluginRegisterWithOptions instead.
func FLBPluginRegister(def unsafe.Pointer, name, desc string) int {
	p := (*FLBPluginProxyDef)(def)
	p._type = FLB_PROXY_OUTPUT_PLUGIN
	p.proxy = FLB_PROXY_GOLANG
	p.flags = 0
	p.name = C.CString(name)
	p.description = C.CString(desc)
	p.event_type = 0
	return 0
}

// Deprecated: Use FLBPluginRegisterWithOptions instead.
func FLBPluginRegisterWithEventType(def unsafe.Pointer, eventType int, name, desc string) int {
	p := (*FLBPluginProxyDef)(def)
	p._type = FLB_PROXY_OUTPUT_PLUGIN
	p.proxy = FLB_PROXY_GOLANG
	p.flags = 0
	p.name = C.CString(name)
	p.description = C.CString(desc)
	p.event_type = C.int(eventType)
	return 0
}

// Deprecated: Use FLBPluginRegisterWithOptions instead.
func FLBPluginRegisterWithConfigMap(def unsafe.Pointer, name, desc string, cmap []ConfigMap) int {
	p := (*FLBPluginProxyDef)(def)
	p._type = FLB_PROXY_OUTPUT_PLUGIN
	p.proxy = FLB_PROXY_GOLANG
	p.flags = 0
	p.name = C.CString(name)
	p.description = C.CString(desc)
	p.event_type = 0
	setConfigMap(p, cmap)
	return 0
}

// Deprecated: Use FLBPluginRegisterWithOptions instead.
func FLBPluginRegisterWithEventTypeAndConfigMap(def unsafe.Pointer, eventType int, name, desc string, cmap []ConfigMap) int {
	p := (*FLBPluginProxyDef)(def)
	p._type = FLB_PROXY_OUTPUT_PLUGIN
	p.proxy = FLB_PROXY_GOLANG
	p.flags = 0
	p.name = C.CString(name)
	p.description = C.CString(desc)
	p.event_type = C.int(eventType)
	setConfigMap(p, cmap)
	return 0
}

// When the FLBPluginInit is triggered by Fluent Bit, a plugin context is passed
// and the next step is to invoke this FLBPluginRegisterWithOptions() function
// to fill the required information: type, proxy type, flags name and description.
func FLBPluginRegisterWithOptions(def unsafe.Pointer, opts ...Option) int {
	o := plugin.Options{}
	for _, opt := range opts {
		opt(&o)
	}
	p := (*FLBPluginProxyDef)(def)
	p._type = FLB_PROXY_OUTPUT_PLUGIN
	p.proxy = FLB_PROXY_GOLANG
	p.flags = 0
	p.name = C.CString(o.Name)
	p.description = C.CString(o.Desc)
	p.event_type = C.int(o.EventType)
	if len(o.CMap) > 0 {
		setConfigMap(p, o.CMap)
	}
	return 0
}

// setConfigMap attaches a typed configuration schema to the plugin definition.
func setConfigMap(p *FLBPluginProxyDef, cmap []ConfigMap) {
	if len(cmap) == 0 {
		return
	}

	cfg := (*C.struct_flb_config_map)(C.calloc(C.size_t(len(cmap)+1), C.sizeof_struct_flb_config_map))
	entries := (*[1 << 28]C.struct_flb_config_map)(unsafe.Pointer(cfg))[:len(cmap):len(cmap)]
	for i, m := range cmap {
		entries[i]._type = C.int(m.Type)
		entries[i].name = C.CString(m.Name)
		entries[i].flags = C.int(m.Flags)
		entries[i].def_value = C.CString(m.DefValue)
		entries[i].desc = C.CString(m.Desc)
	}

	p.config_map = cfg
}

// Release resources allocated by the plugin initialization
func FLBPluginUnregister(def unsafe.Pointer) {
	p := (*FLBPluginProxyDef)(def)
	C.free(unsafe.Pointer(p.name))
	C.free(unsafe.Pointer(p.description))
}

func FLBPluginConfigKey(plugin unsafe.Pointer, key string) string {
	_key := C.CString(key)
	value := C.GoString(C.output_get_property(_key, plugin))
	C.free(unsafe.Pointer(_key))
	return value
}

var contexts sync.Map

// FLBPluginSetContext sets the context for plugin to ctx.
//
// Limit FLBPluginSetContext calls to once per plugin instance for best performance.
func FLBPluginSetContext(plugin unsafe.Pointer, ctx interface{}) {
	// Allocate a byte of memory in the C heap and fill it with '\0',
	// then convert its pointer into the C type void*, represented by unsafe.Pointer.
	// The C string is not managed by Go GC, so it will not be freed automatically.
	i := unsafe.Pointer(C.CString(""))
	// uintptr(i) returns the memory address of i, which is unique in the heap.
	contexts.Store(uintptr(i), ctx)
	p := (*FLBOutPlugin)(plugin)
	p.context.remote_context = i
}

// FLBPluginGetContext reads the context associated with proxyCtx.
func FLBPluginGetContext(proxyCtx unsafe.Pointer) interface{} {
	v, _ := contexts.Load(uintptr(proxyCtx))
	return v
}

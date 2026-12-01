//  Fluent Bit Go!
//  ==============
//  Copyright (C) 2026 The Fluent Bit Go Authors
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

package plugin

/*
#include "flb_plugin.h"
*/
import "C"

const (
	FLB_ERROR = C.FLB_ERROR
	FLB_OK    = C.FLB_OK
	FLB_RETRY = C.FLB_RETRY

	FLB_PROXY_INPUT_PLUGIN  = C.FLB_PROXY_INPUT_PLUGIN
	FLB_PROXY_OUTPUT_PLUGIN = C.FLB_PROXY_OUTPUT_PLUGIN
	FLB_PROXY_GOLANG        = C.FLB_PROXY_GOLANG

	// Configuration map property types.
	FLB_CONFIG_MAP_STR        = C.FLB_CONFIG_MAP_STR
	FLB_CONFIG_MAP_STR_PREFIX = C.FLB_CONFIG_MAP_STR_PREFIX
	FLB_CONFIG_MAP_INT        = C.FLB_CONFIG_MAP_INT
	FLB_CONFIG_MAP_BOOL       = C.FLB_CONFIG_MAP_BOOL
	FLB_CONFIG_MAP_DOUBLE     = C.FLB_CONFIG_MAP_DOUBLE
	FLB_CONFIG_MAP_SIZE       = C.FLB_CONFIG_MAP_SIZE
	FLB_CONFIG_MAP_TIME       = C.FLB_CONFIG_MAP_TIME
	FLB_CONFIG_MAP_DEPRECATED = C.FLB_CONFIG_MAP_DEPRECATED
	FLB_CONFIG_MAP_CLIST      = C.FLB_CONFIG_MAP_CLIST
	FLB_CONFIG_MAP_CLIST_1    = C.FLB_CONFIG_MAP_CLIST_1
	FLB_CONFIG_MAP_CLIST_2    = C.FLB_CONFIG_MAP_CLIST_2
	FLB_CONFIG_MAP_CLIST_3    = C.FLB_CONFIG_MAP_CLIST_3
	FLB_CONFIG_MAP_CLIST_4    = C.FLB_CONFIG_MAP_CLIST_4
	FLB_CONFIG_MAP_SLIST      = C.FLB_CONFIG_MAP_SLIST
	FLB_CONFIG_MAP_SLIST_1    = C.FLB_CONFIG_MAP_SLIST_1
	FLB_CONFIG_MAP_SLIST_2    = C.FLB_CONFIG_MAP_SLIST_2
	FLB_CONFIG_MAP_SLIST_3    = C.FLB_CONFIG_MAP_SLIST_3
	FLB_CONFIG_MAP_SLIST_4    = C.FLB_CONFIG_MAP_SLIST_4
	FLB_CONFIG_MAP_VARIANT    = C.FLB_CONFIG_MAP_VARIANT

	// Configuration map property flags.
	FLB_CONFIG_MAP_MULT        = C.FLB_CONFIG_MAP_MULT
	FLB_CONFIG_MAP_DYNAMIC_ENV = C.FLB_CONFIG_MAP_DYNAMIC_ENV
)

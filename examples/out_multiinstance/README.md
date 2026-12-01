# Example: out_multiinstance

The following example code implements an output plugin that works with multiple
configured instances. It describes how to share context from the specified instance
configuration to the flush callback. Every output plugin goes through 3 callbacks
associated to different phases:

| Plugin Phase   | Necessity | Callback                             |
|----------------|-----------|--------------------------------------|
| Initialization | Mandatory | FLBPluginInit()                      |
| Runtime Flush  | Mandatory | FLBPluginFlush()/FLBPluginFlushCtx() |
| Exit           | Mandatory | FLBPluginExit()                      |

## Returning Status Values

These are the possible return values for any of the callbacks mentioned above:

| Return value | Description                                                                               |
|--------------|-------------------------------------------------------------------------------------------|
| FLB_OK       | The data have been processed normally.                                                    |
| FLB_ERROR    | An internal error have ocurred, the plugin will not handle the set of records/data again. |
| FLB_RETRY    | A recoverable error have ocurred, the engine can try to flush the records/data later.     |

## Plugin Registration

When Fluent Bit loads a Golang output plugin, it looks up and loads the registration
callback that aims to populate the internal structure with plugin name and description:

```go
//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	return output.FLBPluginRegisterWithOptions(
		def,
		output.WithName("multiinstance"),
		output.WithDescription("Testing multiple instances."),
	)
}
```

This function is invoked at start time _before_ any configuration is done inside
the engine.

### Setting event type

By default, Fluent Bit Golang plugins process logs. Optionally, the `event_type`
can be set to allow for metrics by using the `output.WithEventType` option.

```go
//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	return output.FLBPluginRegisterWithOptions(
		def,
		output.WithEventType(output.FLB_OUTPUT_METRICS),
		output.WithName("multiinstance"),
		output.WithDescription("Testing multiple instances."),
	)
}
```

## Plugin Initialization

Before the engine starts, it initializes all plugins that were requested to start.
Upon initialization a configuration context already exists, so the plugin can ask
for configuration parameters or do any other internal checks. The context can also
be set here so it is available during flush. E.g:

```go
//export FLBPluginInit
func FLBPluginInit(plugin unsafe.Pointer) int {
	id, err := strconv.Atoi(output.FLBPluginConfigKey(plugin, "id"))
	if err != nil {
		return output.FLB_ERROR
	}
	output.FLBPluginSetContext(plugin, id)
	return output.FLB_OK
}
```

The function must return `FLB_OK` when it initialized properly or `FLB_ERROR` if
something went wrong. If the plugin reports an error, the engine will _not_ load
the instance.

## Runtime Flush with Context

Upon flush time, when Fluent Bit wants to flush its buffers, the runtime flush
callback will be triggered. The callback will receive the configuration context,
a raw buffer of `msgpack` data with its proper bytes length and the tag associated.

```go
//export FLBPluginFlushCtx
func FLBPluginFlushCtx(ctx, data unsafe.Pointer, length C.int, tag *C.char) int {
	// Type assert context back into the original type for the Go variable.
	id := output.FLBPluginGetContext(ctx).(int)
	log.Printf("[multiinstance] Flush called for id: %d", id)
	return output.FLB_OK
}
```

## Plugin Exit

When Fluent Bit will stop using the instance of the plugin, it will trigger the
exit callback. e.g:

```go
//export FLBPluginExitCtx
func FLBPluginExitCtx(ctx unsafe.Pointer) int {
	return output.FLB_OK
}
```

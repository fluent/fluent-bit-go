# Example: in_gdummy

The following example code implements an input plugin that works with separated
input collecting threads that is introduced in Fluent Bit 1.9. It describes how
to share context from the specified instance configuration to the input callback.
Every input plugin go through 4 callbacks associated to different phases:

| Plugin Phase           | Necessity | Callback                                                           |
|------------------------|-----------|--------------------------------------------------------------------|
| Initialization         | Mandatory | FLBPluginInit()                                                    |
| Input Callback         | Mandatory | FLBPluginInputCallback()/FLBPluginInputCallbackCtx()               |
| Input Cleanup Callback | Optional  | FLBPluginInputCleanupCallback()/FLBPluginInputCleanupCallbackCtx() |
| Exit                   | Mandatory | FLBPluginExit()                                                    |

## Returning Status Values

These are the possible return values for any of the callbacks mentioned above:

| Return value | Description                                                                               |
|--------------|-------------------------------------------------------------------------------------------|
| FLB_OK       | The data have been processed normally.                                                    |
| FLB_ERROR    | An internal error have ocurred, the plugin will not handle the set of records/data again. |
| FLB_RETRY    | A recoverable error have ocurred, the engine can try to flush the records/data later.     |

## Plugin Registration

When Fluent Bit loads a Golang input plugin, it looks up and loads the registration
callback that aims to populate the internal structure with plugin name and description:

```go
//export FLBPluginRegister
func FLBPluginRegister(def unsafe.Pointer) int {
	return input.FLBPluginRegisterWithOptions(
		def,
		input.WithName("gdummy"),
		input.WithDescription("dummy Go!"),
	)
}
```

This function is invoked at start time _before_ any configuration is done inside
the engine.

## Plugin Initialization

Before the engine starts, it initializes all plugins that were requested to start.
Upon initialization a configuration context already exists, so the plugin can ask
for configuration parameters or do any other internal checks. E.g:

```go
//export FLBPluginInit
func FLBPluginInit(ctx unsafe.Pointer) int {
	return input.FLB_OK
}
```

The function must return `FLB_OK` when it initialized properly or `FLB_ERROR` if
something went wrong. If the plugin reports an error, the engine will _not_ load
the instance.

## Input Callback

When Fluent Bit wants to collect logs from Golang input plugin, the input callback
will be triggered. The callback will send a raw buffer of `msgpack` data with it
proper bytes length into Fluent Bit core. `data` will collect the assigned pointer
and this passing pointer should be allocated by C style allocation (C.calloc/C.malloc)
or C.CBytes that is using C style allocation internally.

```go
//export FLBPluginInputCallback
func FLBPluginInputCallback(data *unsafe.Pointer, size *C.size_t) int {
	now := time.Now()

	// To handle nanosecond precision on Golang input plugin, you must wrap up
	// time instances with input.FLBTime type.
	flb_time := input.FLBTime{now}
	message := map[string]string{"message": "dummy"}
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
```

## Input Cleanup Callback

For cleaning up some sort of allocated resources, this callback will be triggered
after _Input Callback_. This callback is mainly used for cleaning up resources not
for the first argument of input callback.

```go
//export FLBPluginInputCleanupCallback
func FLBPluginInputCleanupCallback(data unsafe.Pointer) int {
	// Some sort of cleaning up resources.

	return input.FLB_OK
}
```

## Plugin Exit

When Fluent Bit will stop using the instance of the plugin, it will trigger the
exit callback. e.g:

```go
//export FLBPluginExit
func FLBPluginExit() int {
	return input.FLB_OK
}
```

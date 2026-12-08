# kutils

A collection of reusable Go utility packages for Kumo projects.

## Requirements

- Go 1.27.2 or later

## Installation

```bash
go get github.com/kumo-go/kutils
```

## Packages

| Package | Description |
|---|---|
| `status` | Structured status codes and error values |
| `plugin` | Plugin registration and lifecycle management |
| `timer` | Named cron schedulers and task management |
| `kma_cache` | Common cache interface with memory and Redis backends |
| `compress` | ZIP archive creation and extraction |
| `fileutil` | MIME type detection for uploaded files |
| `hashutil` | Password hashing and MD5 utilities |
| `jsonutil` | JSON object key extraction |
| `eventutil` | System-level event handlers |
| `stacktrace` | Caller location extraction from stack traces |
| `timeutil` | Human-readable duration parsing |

## Usage

### Status

The `status` package provides structured status values. Status codes follow the numbering of `google.rpc.Code`, and the zero value represents success.

```go
import "github.com/kumo-go/kutils/status"

func FindUser(id string) status.Status {
    if id == "" {
        return status.InvalidArgumentErrorf("user ID cannot be empty")
    }

    return status.OkStatus()
}
```

A `Status` implements the standard Go `error` interface.

```go
s := status.NotFoundErrorf("user %q not found", "alice")

if !s.OK() {
    fmt.Println(s.Error())
}
```

Available error constructors include:

- `CancelledErrorf`
- `UnknownErrorf`
- `InvalidArgumentErrorf`
- `DeadlineExceededErrorf`
- `NotFoundErrorf`
- `AlreadyExistsErrorf`
- `PermissionDeniedErrorf`
- `ResourceExhaustedErrorf`
- `FailedPreconditionErrorf`
- `AbortedErrorf`
- `OutOfRangeErrorf`
- `UnimplementedErrorf`
- `InternalErrorf`
- `UnavailableErrorf`
- `DataLossErrorf`
- `UnauthenticatedErrorf`

Source locations can be attached to non-OK statuses:

```go
s := status.InternalErrorf("operation failed")
s.AddSourceLocation(0)

fmt.Println(s.ToString(status.StatusToStringWithSourceLocation))
```

### Plugin

The `plugin` package defines a plugin contract and provides a global registry.

A plugin implements `Entity`:

```go
type Entity interface {
    Name() string
    RouterPath() string
    Dependencies() []string
    Load(ctx context.Context) status.Status
    Unload(ctx context.Context) status.Status
}
```

Register plugins before starting their lifecycle:

```go
if s := plugin.RegistryPlugin(myPlugin); !s.OK() {
    return s
}
```

Registered plugins can be listed or found by name:

```go
plugins := plugin.ListPlugin()

entity, err := plugin.FindPlugin("my-plugin")
if err != nil {
    return err
}
```

Lifecycle operations:

```go
if s := plugin.Load(ctx); !s.OK() {
    return s
}

// Application shutdown.
if s := plugin.Unload(ctx); !s.OK() {
    return s
}
```

The registry preserves registration order:

- `Load` invokes plugins in registration order.
- `Unload` invokes plugins in reverse registration order.
- The registry is sealed when either lifecycle operation begins.
- Registering a plugin after the registry has been sealed causes a panic.

`Load` stops at the first plugin error. `Unload` continues unloading remaining plugins and returns the first error encountered.

### Timer

The `timer` package manages named cron schedulers and their tasks.

```go
import "github.com/kumo-go/kutils/timer"

tm := timer.NewTimerTask()
defer tm.Close()

_, err := tm.AddTaskByFunc(
    "maintenance",
    "@every 5m",
    func() {
        // Perform maintenance.
    },
    "cleanup",
)
if err != nil {
    return err
}
```

Tasks can also be registered through the `Run` method:

```go
type CleanupJob struct{}

func (CleanupJob) Run() {
    // Perform cleanup.
}

_, err := tm.AddTaskByJob(
    "maintenance",
    "@daily",
    CleanupJob{},
    "daily-cleanup",
)
```

Second-level cron expressions are supported by:

- `AddTaskByFuncWithSecond`
- `AddTaskByJobWithSeconds`

Task management includes:

- `FindCron`
- `FindTask`
- `StartCron`
- `StopCron`
- `RemoveTask`
- `RemoveTaskByName`
- `Clear`
- `Close`

Use `Snapshot` to retrieve task information without exposing the internal task maps:

```go
for _, task := range tm.Snapshot() {
    fmt.Printf(
        "%s: %s (%s), next run: %s\n",
        task.CronName,
        task.TaskName,
        task.Spec,
        task.NextRun,
    )
}
```

### Cache

The `kma_cache` package defines a common cache interface with in-memory and Redis implementations.

```go
type Cache interface {
    Get(key string) (any, bool)
    Set(key string, value any, ttl time.Duration)
    SetDefault(key string, value any)
    Increment(key string, n int64) (int64, error)
    IncrementWithExpire(key string, n int64, ttl time.Duration) (int64, error)
    Exists(key string) bool
    Delete(key string)
}
```

Create an in-memory cache:

```go
cache := kma_cache.NewMemoryCache(5 * time.Minute)

cache.Set("user:1", "alice", time.Minute)

if value, ok := cache.Get("user:1"); ok {
    fmt.Println(value)
}
```

Create a Redis-backed cache:

```go
client := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

cache := kma_cache.NewRedisCache(client)
```

Both implementations expose the same `Cache` interface.

The in-memory implementation uses `gkit`'s local cache. The Redis implementation uses `go-redis/v9`.

### ZIP Compression

The `compress` package provides ZIP archive creation and extraction.

Create an archive:

```go
paths, err := compress.Zip(
    "backup.zip",
    "config",
    "data",
)
if err != nil {
    return err
}

fmt.Println(paths)
```

Extract an archive:

```go
paths, err := compress.Unzip("backup.zip", "./restore")
if err != nil {
    return err
}

fmt.Println(paths)
```

Both functions return archive entry paths using forward slashes and without trailing slashes.

Directory contents are traversed recursively. Symbolic links are not supported. Extraction validates archive paths to prevent entries from escaping the destination directory.

### File Utilities

The `fileutil` package detects MIME types from multipart uploads.

```go
mimeType := fileutil.DetectMIME(fileHeader)
```

Detection priority:

1. The uploaded file's `Content-Type` header.
2. The file extension.
3. The file content, using `http.DetectContentType`.

If the file cannot be opened for content detection, the result is `application/octet-stream`.

### Hash Utilities

The `hashutil` package provides bcrypt password hashing and MD5 helpers.

```go
hash := hashutil.BcryptHash("password")

if hashutil.BcryptCheck("password", hash) {
    // Password matches.
}
```

Calculate an MD5 digest:

```go
digest := hashutil.MD5V([]byte("hello"))
```

Calculate an uploaded file's MD5 digest using streaming I/O:

```go
digest, err := hashutil.MD5VFile(fileHeader)
if err != nil {
    return err
}
```

### JSON Utilities

The `jsonutil` package provides JSON object key extraction.

```go
keys, err := jsonutil.GetJSONKeys(`{
    "name": "alice",
    "age": 30,
    "active": true
}`)
if err != nil {
    return err
}

fmt.Println(keys)
```

Keys are returned in their order of appearance in the JSON object.

### System Events

The `eventutil` package provides a global system event manager for reload handlers.

```go
eventutil.GlobalSystemEvents.RegisterReloadHandler(func() error {
    // Reload application configuration.
    return nil
})
```

Trigger registered reload handlers:

```go
if err := eventutil.GlobalSystemEvents.TriggerReload(); err != nil {
    return err
}
```

Handlers execute in registration order. Execution stops when a handler returns an error.

### Stack Traces

The `stacktrace` package extracts the final business-code caller from stack trace text, such as the stack information recorded by zap.

```go
frame, ok := stacktrace.FindFinalCaller(stack)
if ok {
    fmt.Printf("%s:%d %s\n", frame.File, frame.Line, frame.Func)
}
```

The parser skips recognized standard-library, third-party, and framework paths.

### Time Utilities

The `timeutil` package parses duration strings.

```go
d, err := timeutil.ParseDuration("1d5h20m")
if err != nil {
    return err
}

fmt.Println(d)
```

Standard Go duration expressions are supported, with an additional `d` unit for days.

## Dependencies

The module uses the following direct dependencies:

- [go-redis/v9](https://github.com/redis/go-redis)
- [robfig/cron](https://github.com/robfig/cron)
- [gkit](https://github.com/songzhibin97/gkit)
- [testify](https://github.com/stretchr/testify)
- [zap](https://github.com/uber-go/zap)
- [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto)

## Testing

Run all package tests:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

## License

[Apache License 2.0](LICENSE)
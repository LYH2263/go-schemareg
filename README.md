# go-schemareg

Go 实现的 Schema 注册中心：按 subject 注册 Avro/JSON Schema 版本、向后/向前兼容校验、按版本查询。配套 `schemad` 管理服务与静态页。

## 运行

```bash
go test ./... -count=1
go run ./cmd/schemad -addr :8092 -web web
```

浏览器打开 `http://localhost:8092/`：注册 schema、浏览 subject/版本、做兼容检查。

## 库面

```go
r := schemareg.New(schemareg.WithDefaultCompat(schemareg.CompatBackward))
ver, err := r.Register("orders.value", []byte(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`), schemareg.TypeJSON)
raw, err := r.GetSchema("orders.value", ver)
_ = r.CheckCompat("orders.value", []byte(`{...}`), schemareg.TypeJSON)
_ = r.Close()
```

默认兼容级别为 BACKWARD；持久化可选 `WithPersistPath`。

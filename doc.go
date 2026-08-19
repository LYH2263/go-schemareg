// Package schemareg 提供 Schema 注册中心：按 subject 管理 schema 版本、
// 兼容性检查与批量校验。可选将快照持久化到 JSON 文件。
//
// 典型用法：
//
//	r := schemareg.New()
//	ver, err := r.Register("orders", schemaBytes)
//	raw, err := r.GetSchema("orders", ver)
//	ok, err := r.CheckCompat("orders", candidate, schemareg.CompatBackward)
package schemareg

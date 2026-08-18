# EnglishStudy v0.3.1

## 修复

- 修复 macOS / Wails 2.13 构建时 `GenerateView.vue` 的 TypeScript 类型错误。
- 将后端返回的 `length_mode` 规范化为 `auto | manual`，避免普通 `string` 赋值给联合类型。
- 功能和数据库结构与 v0.3.0 完全兼容。

## 升级

直接使用本版本源码重新构建即可，无需删除 `~/EnglishStudyData`。

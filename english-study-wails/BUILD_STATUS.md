# Build and Validation Status — v0.4.1

## 已完成检查

- `vue-tsc --noEmit`：通过
- `vite build`：通过
- Go 全包接口兼容编译：通过
- Go 协议单元测试：通过
- 当前页归档 SQL 行为模拟：通过
- ZIP 完整性检查：打包后执行

## 本次修复验证点

- 当前页按钮打开应用内确认弹窗。
- 取消操作不会修改数据。
- 确认后由 Go 根据当前 `VocabularyQuery` 处理当前页。
- 学习词库归档与已学词汇移回均按 `learning_order` 取当前页。
- 筛选条件、搜索条件、分页大小和页码都包含在后端操作中。
- 不再依赖 JavaScript `window.confirm`。
- 不再通过 Wails 传递当前页 ID 数组。

## macOS

当前环境不能生成 macOS `.app`。请在 macOS 项目目录执行：

```bash
./scripts/build-macos.sh
```

旧数据目录 `~/EnglishStudyData` 可以直接继续使用。

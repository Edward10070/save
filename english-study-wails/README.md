# English Study v0.4.1（本地版）

一个完全本地运行、不需要服务器的英语词汇、文章、听力和复习工具。

- 桌面程序：Go + Wails v2
- 界面：Vue 3 + TypeScript
- 数据库：SQLite（`modernc.org/sqlite`）
- 词表：XLSX / CSV，本项目内置 5,029 个词和中文记忆释义
- 音频：本地 MP3、M4A、WAV、OGG、AAC
- AI：复制 Prompt 到 ChatGPT，再把结构化 JSON 粘贴回程序

程序只是壳子，词汇、文章、练习记录和音频全部保存在外部数据目录中。

## v0.4.1 当前页归档修复

“标记当页学习完成”和“当前页移回学习”已改为应用内确认弹窗，并由 Go 后端按照当前筛选、页码与每页数量直接处理，不再依赖浏览器确认框或前端 ID 数组。

## v0.4.1 主要功能

### 1. 词汇学习与归档

- 每页词数可以自行填写，范围为 10～500，程序会记住设置。
- 可手动勾选、选择接下来 N 个或随机选择 N 个词。
- 一次最多选择 200 个目标词。
- 点击“标记当页学习完成”，将当前页全部词汇归入“已学词汇”。
- 每个词也可以单独归档或移回学习词库。
- 已学词汇使用独立表保存，并始终按照原始学习顺序排列。
- 已学词汇页可以复制词汇，也可以手动选择后生成复习文章。

### 2. 学习文章

- 使用尚未归档的新词生成学习文章 Prompt。
- 自动或手动控制文章长度，默认自然度优先。
- 粘贴 ChatGPT JSON 后，程序校验请求编号、漏词、重复词和例句位置。
- 支持文章正文一键复制、词汇分析、理解题、上传音频、隐藏正文、标记已学、归档和删除。

### 3. 复习文章与听力

- 在“复习中心”从已学词汇中随机抽取 1～200 个词。
- 生成新的复习文章，在新语境中重复接触已经学过的词。
- 学习文章和复习文章分开保存、分开显示。
- 复习文章同样支持上传音频和完整听力训练流程。

### 4. 中译英与英文造句

复习中心提供两种练习：

- **中译英**：ChatGPT 给出中文句子，学习者翻译成英文。
- **英文造句**：ChatGPT 给出中文情境与要求，学习者使用指定词汇造句。

操作流程：

```text
随机抽取 1～5 个已学词
→ 复制“出题 Prompt”到 ChatGPT
→ 粘贴题目 JSON
→ 在系统中填写英文答案
→ 复制“评分 Prompt”到 ChatGPT
→ 粘贴评分 JSON
→ 查看分数、纠正答案、建议和逐词解释
```

评分结果包括：

- 0～100 分
- 总体评价和改进建议
- 推荐的自然英文答案
- 中文详细解释与英文简要解释
- 语法问题
- 更自然的表达
- 每个指定词是否使用、是否自然以及更好的用法

### 5. 词义补全

- 每批最多 30 个词生成词义补全 Prompt。
- 每个词保存简短中文记忆释义。
- 正式定义、使用场景、语法、搭配、注意事项和例句继续使用英文。

### 6. 数据包

- 导出 `.study` 完整备份，包含 SQLite、音频和源词表。
- 导入 `.study` 即可在另一台机器恢复。
- 也可以在程序关闭后直接替换整个数据目录。

## 数据结构

```text
EnglishStudy.app / EnglishStudy.exe
└── data（或 macOS 的 ~/EnglishStudyData）
    ├── study.db
    ├── source/
    │   └── words.xlsx
    └── audio/
```

核心新增表：

```text
vocabulary_archives   # 已学词汇，只保存归档关系和时间
review_exercises      # 中译英/造句题目、答案、Prompt 和评分
```

学习顺序始终来自 `vocabulary.learning_order`，所以先后归档不会改变词汇展示顺序。

## 项目结构

```text
english-study-wails/
├── main.go / app.go / files.go
├── internal/
│   ├── importer/       # XLSX/CSV 导入
│   ├── protocol/       # 文章、词义补全、复习练习 JSON 协议
│   └── store/          # SQLite 表、迁移和查询
├── frontend/
│   └── src/
│       ├── views/      # 词汇、文章、复习、设置页面
│       └── api/        # Wails 调用封装
└── data/
    └── source/words.xlsx
```

## macOS 构建

```bash
chmod +x scripts/setup-macos.sh scripts/build-macos.sh
./scripts/setup-macos.sh
./scripts/build-macos.sh
```

已经执行过环境安装时，可以直接运行：

```bash
./scripts/build-macos.sh
```

输出通常位于：

```text
release/EnglishStudy.app
```

macOS 默认数据目录：

```text
~/EnglishStudyData
```

**升级 v0.4.1 时不要删除该目录。** 程序首次启动会自动增加新表和字段，原来的词汇、中文释义、文章、文章归档、学过标记和音频都会保留。

可以通过环境变量指定其他目录：

```bash
ENGLISH_STUDY_DATA_DIR=/path/to/data ./build/bin/EnglishStudy.app/Contents/MacOS/EnglishStudy
```

## Windows 构建

要求：

- Go 1.23+
- Node.js 20+
- WebView2 Runtime
- 能够访问 Go Modules 和 npm

PowerShell：

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\scripts\setup-windows.ps1
.\scripts\build-windows.ps1
```

输出：

```text
release/EnglishStudy/
├── EnglishStudy.exe
└── data/
```

## 开发运行

```bash
wails dev
```

## 中文释义列

自定义 XLSX/CSV 可以使用以下任一表头：

```text
meaning_zh
meaning_hint_zh
chinese_meaning
chinese_definition
中文意思
中文释义
```

系统优先读取这些字段。内置词表已经为全部 5,029 个词提供中文记忆释义。完整语义仍以英文 `word_senses` 为准。

中文释义数据来源与许可见：

```text
THIRD_PARTY_NOTICES.md
licenses/ECDICT-LICENSE.txt
```

## 当前范围

当前交付为桌面版源码，可构建 Windows、macOS 和 Linux 应用。iOS/Android 原生封装尚未包含；Vue 页面、SQLite 结构和 JSON 协议可以继续复用到后续移动端版本。

# English Learning Protocol 1.0

所有 ChatGPT 返回内容必须是一个合法 JSON 对象，不要使用 Markdown 代码块，也不要在 JSON 前后添加文字。

统一外层结构：

```json
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "具体消息类型",
  "request_id": "需要关联请求时填写",
  "payload": {}
}
```

## 1. 文章协议：`article_result`

学习文章使用 `AR-...` 请求编号，复习文章使用 `RR-...` 请求编号。数据库中的 `purpose` 分别为 `study` 和 `review`。

关键校验：

- `request_id` 必须和系统生成的请求一致。
- 每个目标词只能出现于 `used_words` 或 `unused_words` 一次。
- 两组词汇的合集必须等于原目标词集合。
- `used_words[].occurrences[].sentence` 必须能在正文中找到。
- 一次最多 200 个目标词。
- 复习文章只能使用已经进入词汇归档的词。

自动长度由后端根据目标词数量和文章类型计算。Prompt 明确要求自然度、词汇覆盖和可读性优先，并允许约 ±15% 浮动。

## 2. 词义补全：`vocabulary_enrichment_result`

规则：

- 每批最多 30 个词。
- 每个词必须提供 `meaning_zh`，作为简短中文记忆释义。
- `meaning_zh` 收录主要现代常用中文意思，多义项使用中文分号。
- 每个词至少提供一个 `sense`。
- 除 `meaning_zh` 外，定义、场景、语法、注意事项和例句使用英文。
- `importance` 为 `core`、`useful` 或 `recognition`。

示例：

```json
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "vocabulary_enrichment_result",
  "payload": {
    "words": [
      {
        "input_word": "kill",
        "meaning_zh": "杀死；终止；消磨时间",
        "senses": [
          {
            "sense_order": 1,
            "part_of_speech": "verb",
            "definition_en": "To cause a person, animal, or other living thing to die.",
            "usage_context_en": "Used for the literal ending of a life.",
            "register": "neutral",
            "importance": "core",
            "grammar_pattern": "kill + person/animal",
            "common_collocations": ["kill an animal"],
            "examples": ["The disease can kill young animals."],
            "caution_en": "The literal meaning is strong and should be used carefully."
          }
        ]
      }
    ]
  }
}
```

## 3. 复习题目：`review_exercise_result`

系统先从已学词汇随机选择 1～5 个词，生成 `EX-...` 请求编号。支持：

- `translation`：中译英。
- `sentence`：根据情境进行英文造句。

ChatGPT 返回结构：

```json
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "review_exercise_result",
  "request_id": "EX-20260711-120000-ABC123",
  "payload": {
    "exercise_type": "translation",
    "instruction_zh": "请把下面句子翻译成自然英文。",
    "question_zh": "我在等公交车时读新闻来消磨时间。",
    "scenario_en": "A person is waiting for a bus.",
    "required_words": ["kill", "time"],
    "reference_answer": "I read the news to kill time while waiting for the bus.",
    "evaluation_points": ["meaning", "grammar", "collocation", "naturalness"]
  }
}
```

校验：

- 请求编号、练习类型必须一致。
- `required_words` 必须与系统抽取的词完全一致。
- 中文只用于题目和说明。
- 必须给出英文参考答案，但系统在学习者作答前不主动显示。

## 4. 复习评分：`review_evaluation_result`

学习者写完答案后，系统把题目、参考答案和用户答案生成评分 Prompt。

返回结构：

```json
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "review_evaluation_result",
  "request_id": "EX-20260711-120000-ABC123",
  "payload": {
    "score": 86,
    "level": "good",
    "verdict_zh": "意思准确，但时间状语的位置可以更自然。",
    "corrected_answer": "I read the news to kill time while waiting for the bus.",
    "feedback_zh": "整体表达清楚，固定搭配使用正确。",
    "explanation_zh": "详细中文解释。",
    "explanation_en": "Use 'kill time' as a fixed expression.",
    "grammar_issues": ["Avoid an unnecessary article before 'time'."],
    "natural_expressions": ["while waiting for the bus"],
    "vocabulary_feedback": [
      {
        "word": "kill",
        "used": true,
        "natural": true,
        "feedback_zh": "正确使用了固定搭配 kill time。",
        "better_usage": "kill time while waiting"
      }
    ]
  }
}
```

校验：

- 分数必须为 0～100。
- 请求编号必须和原练习一致。
- `vocabulary_feedback` 必须覆盖全部指定词。
- 每个词只能出现一次。

## 5. JSON 清理

程序会尝试去除 ChatGPT 偶尔返回的 Markdown JSON 代码块（开头的 ` ```json ` 和结尾的 ` ``` `）。

但仍然建议 Prompt 中始终要求“只返回一个 JSON 对象”。

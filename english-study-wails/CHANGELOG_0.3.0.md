# English Study v0.3.0

## Article length automation

- Removed the mandatory target-length field from the normal generation form.
- Added automatic length calculation based on selected vocabulary count.
- Added article-type adjustments:
  - dialogue, conversation, interview, chat: slightly shorter;
  - news, report, essay, explanation, article: slightly longer.
- Rounded automatic values to the nearest 10 words and constrained them to 100-1,200 words.
- Added an advanced manual override with an 80-2,000 word validation range.
- Added the effective length and length mode to the generated Prompt result.
- Changed Prompt wording so naturalness, coverage, and readability take priority over exact word count; about ±15% variation is accepted.

## Compatibility

- No SQLite migration is required.
- Existing vocabulary, articles, audio, archives, and study status remain unchanged.
- All v0.2.0 features are retained.

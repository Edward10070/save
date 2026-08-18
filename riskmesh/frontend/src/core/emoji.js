export const EMOJI = [
  '😀', '😃', '😄', '😁', '😆', '😅', '😂', '🤣', '😊', '🙂', '🙃', '😉',
  '😌', '😍', '🥰', '😘', '😎', '🤔', '😮', '😢', '😭', '😡', '🤝', '👍',
  '👎', '👏', '🙏', '💪', '🎉', '🔥', '❤️', '💔', '⭐', '✅', '❌', '💡',
  '🚀', '☕', '🍀', '🎁', '📌', '💬', '🙌', '🤗', '😴', '🤩', '🥳', '🤖'
]

export function insertAtCaret(input, value) {
  const start = input.selectionStart ?? input.value.length
  const end = input.selectionEnd ?? start
  input.value = input.value.slice(0, start) + value + input.value.slice(end)
  const caret = start + value.length
  input.setSelectionRange(caret, caret)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

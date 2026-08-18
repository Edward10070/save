<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { api, type Vocabulary } from '../api/app'

const props = withDefaults(defineProps<{ selected: Vocabulary[]; purpose?: 'study' | 'review' }>(), { purpose: 'study' })
const emit = defineEmits<{ articles: [purpose: 'study' | 'review'] }>()

const form = reactive({
  article_type: 'funny short story',
  topic: props.purpose === 'review' ? 'reviewing familiar vocabulary in a fresh daily-life situation' : 'daily life',
  cefr_level: 'B1',
  target_length: 180,
  manual_target_length: false,
  style: 'natural, engaging, and easy to follow',
  must_use_all: false,
})
const prompt = ref('')
const requestCode = ref('')
const jsonText = ref('')
const busy = ref(false)
const message = ref('')
const error = ref('')
const advancedOpen = ref(false)
const effectiveLength = ref(0)
const lengthMode = ref<'auto' | 'manual'>('auto')
const words = computed(() => props.selected.map((x) => x.prompt_word))
const title = computed(() => props.purpose === 'review' ? '生成复习文章' : '生成学习文章')

function suggestLength(count: number, articleType: string) {
  const safeCount = Math.max(1, count)
  let length = 80 + safeCount * 10
  const kind = articleType.trim().toLowerCase()
  if (['dialogue', 'conversation', 'interview', 'chat'].some((x) => kind.includes(x))) length = Math.floor(length * 0.85)
  else if (['news', 'report', 'essay', 'explanation', 'article'].some((x) => kind.includes(x))) length = Math.floor(length * 1.12)
  length = Math.min(1200, Math.max(100, length))
  return Math.round(length / 10) * 10
}

const automaticLength = computed(() => suggestLength(props.selected.length, form.article_type))
const displayedLength = computed(() => form.manual_target_length ? form.target_length : automaticLength.value)

async function build() {
  if (!props.selected.length) return
  if (props.selected.length > 200) { error.value = '一次最多使用 200 个词汇'; return }
  busy.value = true
  error.value = ''
  try {
    const r = await api.BuildArticlePrompt({ purpose: props.purpose, word_ids: props.selected.map((x) => x.id), ...form })
    prompt.value = r.prompt
    requestCode.value = r.request_code
    effectiveLength.value = r.effective_target_length
    lengthMode.value = r.length_mode === 'manual' ? 'manual' : 'auto'
    message.value = `Prompt 已生成，建议长度约 ${r.effective_target_length} 词`
  } catch (e: any) { error.value = String(e) }
  finally { busy.value = false }
}

async function copyPrompt() {
  await navigator.clipboard.writeText(prompt.value)
  message.value = 'Prompt 已复制'
}

async function repairOnPaste(event: ClipboardEvent) {
  const pasted = event.clipboardData?.getData('text') || ''
  if (!pasted.trim()) return
  event.preventDefault()
  busy.value = true
  error.value = ''
  try {
    jsonText.value = await api.RepairJSON(pasted)
    message.value = 'JSON 已自动修复并格式化，可直接导入'
  } catch (e: any) {
    jsonText.value = pasted
    error.value = `自动修复失败，请检查 JSON：${String(e)}`
  } finally { busy.value = false }
}

async function importArticle() {
  busy.value = true
  error.value = ''
  try {
    const r = await api.ImportArticleJSON(jsonText.value)
    message.value = `文章《${r.title}》已导入`
    jsonText.value = ''
    emit('articles', props.purpose)
  } catch (e: any) { error.value = String(e) }
  finally { busy.value = false }
}
</script>

<template>
  <section class="page-header hero-header generate-hero">
    <div>
      <p class="eyebrow">{{ purpose === 'review' ? 'REVIEW ARTICLE' : 'LEARNING ARTICLE' }}</p>
      <h1>{{ title }}</h1>
      <p>{{ purpose === 'review' ? '使用已经归档的词汇，在新语境中重复理解并配合音频复习。' : '用新词生成结构化文章，导入后继续做阅读与听力。' }}</p>
    </div>
    <span class="purpose-badge" :class="purpose">{{ purpose === 'review' ? '复习模式' : '学习模式' }}</span>
  </section>

  <div v-if="message" class="alert success" @click="message = ''">{{ message }}</div>
  <div v-if="error" class="alert error pre" @click="error = ''">{{ error }}</div>

  <section v-if="!selected.length" class="card empty-page">
    <h2>还没有选择词汇</h2>
    <p>{{ purpose === 'review' ? '先到“复习中心”从已学归档中随机抽取词汇。' : '先到“词汇学习”页面选择一批单词。' }}</p>
  </section>

  <template v-else>
    <section class="card selected-panel">
      <strong>{{ selected.length }} / 200 个目标词</strong>
      <p>{{ words.join(', ') }}</p>
    </section>

    <section class="card form-grid polished-form">
      <label>文章类型<input v-model="form.article_type" placeholder="funny short story"></label>
      <label>主题<input v-model="form.topic" placeholder="daily life"></label>
      <label>难度<select v-model="form.cefr_level"><option>A2</option><option>B1</option><option>B2</option><option>C1</option></select></label>
      <div class="auto-length-box"><span>文章长度</span><strong>自动 · 约 {{ automaticLength }} 词</strong><small>自然度优先，允许约 ±15% 浮动</small></div>
      <label class="span-2">风格<input v-model="form.style"></label>
      <label class="checkbox-label"><input v-model="form.must_use_all" type="checkbox">尽量使用全部词汇，但不为了塞词破坏自然度</label>
      <div class="span-2 advanced-panel">
        <button class="btn text advanced-toggle" type="button" @click="advancedOpen = !advancedOpen">{{ advancedOpen ? '收起高级设置' : '高级设置' }}</button>
        <div v-if="advancedOpen" class="advanced-content">
          <label class="checkbox-label compact"><input v-model="form.manual_target_length" type="checkbox">手动覆盖自动长度</label>
          <label v-if="form.manual_target_length">手动目标长度<input v-model.number="form.target_length" type="number" min="80" max="2500"></label>
          <p v-else class="muted">当前会自动使用约 {{ automaticLength }} 词。</p>
        </div>
      </div>
      <div class="span-2 build-row">
        <div><strong>本次建议：约 {{ displayedLength }} 词</strong><small>{{ form.manual_target_length ? '使用手动长度' : '根据词数和文章类型自动计算' }}</small></div>
        <button class="btn primary" :disabled="busy" @click="build">生成完整 Prompt</button>
      </div>
    </section>

    <section v-if="prompt" class="workflow-grid">
      <div class="card">
        <div class="card-title"><div><span>STEP 1</span><h2>复制到 ChatGPT</h2></div><button class="btn secondary" @click="copyPrompt">复制 Prompt</button></div>
        <p class="muted">请求编号：{{ requestCode }} · {{ lengthMode === 'auto' ? '自动长度' : '手动长度' }}约 {{ effectiveLength }} 词</p>
        <textarea class="code-area huge" readonly :value="prompt"></textarea>
      </div>
      <div class="card">
        <div class="card-title"><div><span>STEP 2</span><h2>粘贴返回内容</h2></div></div>
        <p class="muted">粘贴后会自动提取 Markdown 中的 JSON，并修复常见格式问题。</p>
        <textarea v-model="jsonText" @paste="repairOnPaste" class="code-area huge" placeholder="粘贴 ChatGPT 返回的 Markdown / JSON"></textarea>
        <button class="btn primary full" :disabled="busy || !jsonText.trim()" @click="importArticle">校验并导入{{ purpose === 'review' ? '复习' : '学习' }}文章</button>
      </div>
    </section>
  </template>
</template>

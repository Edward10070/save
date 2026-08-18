<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type ArticleSummary } from '../api/app'
import LoadingBlock from '../components/LoadingBlock.vue'

const props=withDefaults(defineProps<{archived?:boolean;purpose?:'study'|'review'|'all'}>(),{archived:false,purpose:'study'})
const emit=defineEmits<{changed:[]}>()
const list=ref<ArticleSummary[]>([])
const article=ref<any>(null)
const busy=ref(false)
const error=ref('')
const message=ref('')
const hideText=ref(false)
const showAnswers=ref(false)

const highlighted=computed(()=>{
  if(!article.value)return ''
  let text=escapeHtml(article.value.content)
  const forms:string[]=[]
  for(const w of article.value.used_words||[])forms.push(w.input_word,...(w.surface_forms||[]))
  const unique=[...new Set(forms.filter(Boolean))].sort((a,b)=>b.length-a.length)
  for(const f of unique){
    const escaped=f.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')
    text=text.replace(new RegExp(`\\b(${escaped})\\b`,'gi'),'<mark>$1</mark>')
  }
  return text.replace(/\n/g,'<br>')
})

function escapeHtml(v:string){return v.replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]||c))}

async function load(){
  busy.value=true
  error.value=''
  try{
    list.value=await api.ListArticles(300,props.archived===true,props.purpose==='all'?'':props.purpose)
    if(article.value&&!list.value.some(x=>x.id===article.value.id))article.value=null
    if(!article.value&&list.value.length)await readArticle(list.value[0].id)
  }catch(e:any){error.value=String(e)}finally{busy.value=false}
}

async function readArticle(id:number){
  article.value=await api.GetArticle(id)
  hideText.value=false
  showAnswers.value=false
}

async function open(id:number){
  busy.value=true
  error.value=''
  try{await readArticle(id)}catch(e:any){error.value=String(e)}finally{busy.value=false}
}

async function copyArticle(){
  if(!article.value)return
  const text=`${article.value.title}\n\n${article.value.content}`
  try{
    if(navigator.clipboard?.writeText){
      await navigator.clipboard.writeText(text)
    }else{
      const area=document.createElement('textarea')
      area.value=text
      area.style.position='fixed'
      area.style.opacity='0'
      document.body.appendChild(area)
      area.select()
      if(!document.execCommand('copy'))throw new Error('copy command failed')
      area.remove()
    }
    message.value='文章已复制，可以直接粘贴'
  }catch(e:any){error.value=`复制失败：${String(e)}`}
}

async function attach(){
  if(!article.value)return
  try{article.value.audio=await api.ChooseAndAttachAudio(article.value.id);message.value='语音已保存';await load();emit('changed')}
  catch(e:any){if(!String(e).includes('no file selected'))error.value=String(e)}
}

async function removeAudio(){
  if(!article.value)return
  try{await api.RemoveAudio(article.value.id);article.value.audio=null;message.value='语音已删除';await load();emit('changed')}
  catch(e:any){error.value=String(e)}
}

async function toggleStudied(){
  if(!article.value)return
  try{
    const summary=await api.SetArticleStudied(article.value.id,!article.value.studied)
    article.value.studied=summary.studied
    article.value.studied_at=summary.studied_at
    const item=list.value.find(x=>x.id===summary.id)
    if(item)Object.assign(item,summary)
    message.value=summary.studied?'已标记为学过':'已取消“学过”标记'
    emit('changed')
  }catch(e:any){error.value=String(e)}
}

async function toggleArchive(){
  if(!article.value)return
  try{
    await api.SetArticleArchived(article.value.id,!article.value.archived)
    message.value=article.value.archived?'已移回文章库':'已放入归档文件夹'
    article.value=null
    await load()
    emit('changed')
  }catch(e:any){error.value=String(e)}
}

async function deleteArticle(){
  if(!article.value)return
  if(!window.confirm(`确定永久删除《${article.value.title}》吗？文章分析和绑定语音也会一起删除。`))return
  try{
    await api.DeleteArticle(article.value.id)
    message.value='文章已永久删除'
    article.value=null
    await load()
    emit('changed')
  }catch(e:any){error.value=String(e)}
}

onMounted(load)
</script>

<template>
  <section class="page-header hero-header article-library-hero">
    <div>
      <p class="eyebrow">{{archived?'ARTICLE ARCHIVE':(purpose==='review'?'REVIEW LIBRARY':'STUDY LIBRARY')}}</p>
      <h1>{{archived?'文章归档':(purpose==='review'?'复习文章与听力':'学习文章与听力')}}</h1>
      <p>{{archived?'学习文章和复习文章归档后统一保存在这里。':(purpose==='review'?'复习文章与学习文章完全分开，并可继续上传音频训练听力。':'新词学习文章、词汇解析和听力音频都保存在本机。')}}</p>
    </div>
  </section>
  <div v-if="message" class="alert success" @click="message=''">{{message}}</div>
  <div v-if="error" class="alert error pre" @click="error=''">{{error}}</div>
  <LoadingBlock v-if="busy&&!list.length" />
  <section v-else-if="!list.length" class="card empty-page">
    <h2>{{archived?'文章归档是空的':(purpose==='review'?'还没有复习文章':'还没有学习文章')}}</h2>
    <p>{{archived?'在文章详情点击“归档”后，文章会移动到这里。':(purpose==='review'?'到复习中心随机抽词并生成复习文章。':'选择新词生成 Prompt，再导入 ChatGPT 返回的 JSON。')}}</p>
  </section>
  <section v-else class="articles-layout">
    <aside class="article-list card">
      <button v-for="a in list" :key="a.id" :class="{active:article?.id===a.id}" @click="open(a.id)">
        <div><strong>{{a.title}}</strong><span>{{a.article_type}} · {{a.cefr_level}}</span><span v-if="archived" class="article-kind">{{a.purpose==='review'?'复习文章':'学习文章'}}</span><span class="article-flags"><em v-if="a.studied">已学</em><em v-if="a.archived">已归档</em></span></div>
        <i v-if="a.has_audio">♪</i>
      </button>
    </aside>
    <article v-if="article" class="article-detail">
      <section class="card article-hero">
        <div><p class="eyebrow">{{article.purpose==='review'?'REVIEW':'STUDY'}} · {{article.article_type}} · {{article.cefr_level}}</p><h1>{{article.title}}</h1><p>{{article.topic}} · {{article.word_count}} words</p></div>
        <div class="header-actions article-actions">
          <button class="btn primary" @click="copyArticle">一键复制文章</button>
          <button class="btn secondary" :class="{success:article.studied}" @click="toggleStudied">{{article.studied?'已学过':'标记学过'}}</button>
          <button class="btn secondary" @click="toggleArchive">{{article.archived?'移回文章库':'归档'}}</button>
          <button class="btn danger-outline" @click="deleteArticle">删除</button>
          <button class="btn ghost" @click="hideText=!hideText">{{hideText?'显示正文':'隐藏正文做听力'}}</button>
          <button class="btn secondary" @click="attach">{{article.audio?'更换语音':'添加语音'}}</button>
        </div>
      </section>
      <section v-if="article.audio" class="card audio-card"><div><strong>{{article.audio.original_filename}}</strong><small>本地音频</small></div><audio controls :src="article.audio.url"></audio><button class="btn text danger" @click="removeAudio">删除</button></section>
      <section class="card reading"><div v-if="hideText" class="hidden-text"><strong>正文已隐藏</strong><p>先播放上方音频，完成听力后再显示正文。</p></div><div v-else class="article-text" v-html="highlighted"></div></section>
      <section v-if="article.summary_en" class="card"><p class="eyebrow">SUMMARY</p><p>{{article.summary_en}}</p></section>
      <section class="analysis-grid">
        <div class="card"><h2>Used vocabulary</h2><div v-for="w in article.used_words" :key="w.id" class="word-analysis"><header><strong>{{w.input_word}}</strong><span v-if="w.is_key" class="pill">key</span></header><div v-for="o in w.occurrences" :key="o.sentence" class="occurrence"><blockquote>{{o.sentence}}</blockquote><p><b>Meaning:</b> {{o.meaning_in_context}}</p><p><b>Usage:</b> {{o.usage_explanation}}</p><p><b>Grammar:</b> {{o.grammar}}</p><p><b>Why natural:</b> {{o.why_it_is_natural}}</p></div><p v-if="w.common_patterns?.length"><b>Patterns:</b> {{w.common_patterns.join(', ')}}</p><ul><li v-for="c in w.cautions" :key="c">{{c}}</li></ul></div></div>
        <div class="card"><h2>Unused vocabulary</h2><div v-if="!article.unused_words?.length" class="empty compact">All selected words were used naturally.</div><div v-for="w in article.unused_words" :key="w.id" class="word-analysis"><header><strong>{{w.input_word}}</strong></header><p>{{w.unused_reason_en}}</p><blockquote v-if="w.suggested_sentence_en">{{w.suggested_sentence_en}}</blockquote></div></div>
      </section>
      <section v-if="article.comprehension_questions?.length" class="card"><div class="card-title"><h2>Listening questions</h2><button class="btn secondary" @click="showAnswers=!showAnswers">{{showAnswers?'隐藏答案':'显示答案'}}</button></div><ol class="questions"><li v-for="q in article.comprehension_questions" :key="q.question"><strong>{{q.question}}</strong><p v-if="showAnswers">{{q.answer}}</p></li></ol></section>
    </article>
  </section>
</template>

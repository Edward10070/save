<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api, type Vocabulary, type VocabularyQuery } from '../api/app'
import AppModal from '../components/AppModal.vue'
import LoadingBlock from '../components/LoadingBlock.vue'

const props=withDefaults(defineProps<{selected:Vocabulary[];archived?:boolean}>(),{archived:false})
const emit=defineEmits<{selection:[Vocabulary[]];generate:[];changed:[]}>()
const savedSize=Number(localStorage.getItem(props.archived?'archivedVocabularyPageSize':'vocabularyPageSize'))||50
const query=reactive<VocabularyQuery>({search:'',oxford_level:'',usage_scene_major:'',priority:'',learning_status:'',enrichment_status:'',archived:props.archived,limit:savedSize,offset:0})
const pageSizeInput=ref(savedSize)
const page=ref<{items:Vocabulary[];total:number;limit:number;offset:number}>({items:[],total:0,limit:savedSize,offset:0})
const options=ref<any>({oxford_levels:[],usage_scenes_major:[],priorities:[],learning_statuses:[],enrichment_statuses:[]})
const busy=ref(false);const message=ref('');const error=ref('');const detail=ref<Vocabulary|null>(null)
const selectionCount=ref(15);const selectedMap=ref(new Map<number,Vocabulary>())
const enrichmentPrompt=ref('');const enrichmentJSON=ref('');const showEnrichment=ref(false);const enrichmentBusy=ref(false)
const showPageArchiveConfirm=ref(false)
let searchTimer:number|undefined

watch(()=>props.selected,(v:Vocabulary[])=>{selectedMap.value=new Map(v.map((x:Vocabulary)=>[x.id,x]))},{immediate:true,deep:true})
watch(()=>query.search,()=>{window.clearTimeout(searchTimer);searchTimer=window.setTimeout(()=>{query.offset=0;load()},250)})
const selectedWords=computed(()=>[...selectedMap.value.values()].sort((a,b)=>a.learning_order-b.learning_order))
const currentPage=computed(()=>Math.floor(query.offset/query.limit)+1)
const totalPages=computed(()=>Math.max(1,Math.ceil(page.value.total/query.limit)))

async function load(){busy.value=true;error.value='';try{page.value=await api.ListVocabulary({...query});if(query.offset>=page.value.total&&query.offset>0){query.offset=Math.max(0,(Math.ceil(page.value.total/query.limit)-1)*query.limit);page.value=await api.ListVocabulary({...query})}}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function loadOptions(){try{options.value=await api.GetFilterOptions()}catch(e:any){error.value=String(e)}}
function toggle(v:Vocabulary){if(selectedMap.value.has(v.id))selectedMap.value.delete(v.id);else{if(selectedMap.value.size>=200){error.value='一次最多选择 200 个词汇';return}selectedMap.value.set(v.id,v)}selectedMap.value=new Map(selectedMap.value);emit('selection',selectedWords.value)}
function clearSelection(){selectedMap.value.clear();selectedMap.value=new Map();emit('selection',[])}
async function autoSelect(random:boolean){selectionCount.value=Math.min(200,Math.max(1,Number(selectionCount.value)||15));busy.value=true;try{const words=await api.SelectWords({...query,limit:selectionCount.value,offset:0},selectionCount.value,random);selectedMap.value=new Map(words.map((x:Vocabulary)=>[x.id,x]));emit('selection',words);message.value=`已选择 ${words.length} 个词`}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function openDetail(id:number){try{detail.value=await api.GetVocabulary(id)}catch(e:any){error.value=String(e)}}
async function copyWords(){await navigator.clipboard.writeText(selectedWords.value.map(x=>x.prompt_word).join(', '));message.value='词汇已复制'}
async function beginEnrichment(){if(!selectedWords.value.length)return;enrichmentBusy.value=true;error.value='';try{const r=await api.BuildVocabularyEnrichmentPrompt(selectedWords.value.map(x=>x.id));enrichmentPrompt.value=r.prompt;enrichmentJSON.value='';showEnrichment.value=true}catch(e:any){error.value=String(e)}finally{enrichmentBusy.value=false}}
async function importEnrichment(){enrichmentBusy.value=true;try{const r=await api.ImportVocabularyEnrichmentJSON(selectedWords.value.map(x=>x.id),enrichmentJSON.value);message.value=`已补全 ${r.imported} 个词`;showEnrichment.value=false;await load()}catch(e:any){error.value=String(e)}finally{enrichmentBusy.value=false}}
async function copyText(text:string){await navigator.clipboard.writeText(text);message.value='Prompt 已复制'}
function changePage(delta:number){const next=query.offset+delta*query.limit;if(next<0||next>=page.value.total)return;query.offset=next;load()}
function applyPageSize(){const n=Math.min(500,Math.max(10,Math.round(Number(pageSizeInput.value)||50)));pageSizeInput.value=n;query.limit=n;query.offset=0;localStorage.setItem(props.archived?'archivedVocabularyPageSize':'vocabularyPageSize',String(n));load()}
function removeFromSelection(ids:number[]){for(const id of ids)selectedMap.value.delete(id);selectedMap.value=new Map(selectedMap.value);emit('selection',selectedWords.value)}
async function setArchived(v:Vocabulary, archived:boolean){try{await api.SetVocabularyArchived(v.id,archived);removeFromSelection([v.id]);message.value=archived?`“${v.word}”已学完并归档`:`“${v.word}”已移回学习词库`;if(detail.value?.id===v.id)detail.value=null;await load();emit('changed')}catch(e:any){error.value=String(e)}}
function openPageArchiveConfirm(){if(!page.value.items.length||busy.value)return;error.value='';showPageArchiveConfirm.value=true}
async function confirmPageArchive(){if(!page.value.items.length)return;busy.value=true;error.value='';const visibleIDs=page.value.items.map(x=>x.id);try{const count=await api.SetVocabularyPageArchived({...query},!props.archived);showPageArchiveConfirm.value=false;if(count===0){message.value='当前页没有可处理的词汇';await load();return}removeFromSelection(visibleIDs);message.value=props.archived?`已将当前页 ${count} 个词移回学习词库`:`当前页 ${count} 个词已标记学习完成并归档`;await load();emit('changed')}catch(e:any){error.value=`当前页操作失败：${String(e)}`}finally{busy.value=false}}
onMounted(()=>{load();loadOptions()})
</script>

<template>
  <section class="page-header hero-header">
    <div><p class="eyebrow">{{archived?'LEARNED VOCABULARY':'VOCABULARY JOURNEY'}}</p><h1>{{archived?'已学词汇归档':'词汇学习'}}</h1><p>{{archived?'所有学过的词按原始学习顺序保存在这里，可用于随机复习。':'按自己的节奏分页学习，学完一页就整页归档。'}}</p></div>
    <div class="header-actions">
      <button class="btn secondary" :disabled="!selectedWords.length" @click="copyWords">复制词汇</button>
      <button class="btn primary" :disabled="!selectedWords.length" @click="emit('generate')">{{archived?'用所选词生成复习文章':'生成学习文章'}}</button>
      <button class="btn success-outline" :disabled="!page.items.length||busy" @click="openPageArchiveConfirm">{{archived?'当前页移回学习':'✓ 标记当页学习完成'}}</button>
    </div>
  </section>
  <div v-if="message" class="alert success" @click="message=''">{{message}}</div><div v-if="error" class="alert error" @click="error=''">{{error}}</div>
  <section class="card filters modern-filters">
    <input v-model="query.search" class="search" placeholder="搜索单词、翻译、词组或例句" />
    <select v-model="query.oxford_level" @change="query.offset=0;load()"><option value="">全部级别</option><option v-for="x in options.oxford_levels" :key="x">{{x}}</option></select>
    <select v-model="query.usage_scene_major" @change="query.offset=0;load()"><option value="">全部场景</option><option v-for="x in options.usage_scenes_major" :key="x">{{x}}</option></select>
    <select v-model="query.priority" @change="query.offset=0;load()"><option value="">全部优先级</option><option v-for="x in options.priorities" :key="x">{{x}}</option></select>
    <select v-model="query.enrichment_status" @change="query.offset=0;load()"><option value="">全部补全状态</option><option v-for="x in options.enrichment_statuses" :key="x">{{x}}</option></select>
  </section>
  <section class="selection-bar card">
    <div><strong>{{archived?'已选复习词':'已选择'}} {{selectedWords.length}} / 200</strong><span v-if="selectedWords.length">{{selectedWords.slice(0,12).map(x=>x.prompt_word).join(', ')}}{{selectedWords.length>12?'…':''}}</span><span v-else>{{archived?'可选择词汇查看详情或复制':'勾选需要生成文章的词汇'}}</span></div>
    <div class="inline-actions wrap-actions">
      <label class="compact-field">每页<input v-model.number="pageSizeInput" type="number" min="10" max="500" @keyup.enter="applyPageSize" /></label><button class="btn ghost" @click="applyPageSize">应用</button>
      <label class="compact-field">选择<input v-model.number="selectionCount" type="number" min="1" max="200" /></label><button class="btn ghost" @click="autoSelect(false)">接下来 N 个</button><button class="btn ghost" @click="autoSelect(true)">随机 N 个</button>
      <button class="btn ghost" :disabled="!selectedWords.length||selectedWords.length>30" @click="beginEnrichment">补全词义</button><button class="btn text" @click="clearSelection">清空</button>
    </div>
  </section>
  <section class="card table-card vocabulary-table-card">
    <LoadingBlock v-if="busy" />
    <table v-else><thead><tr><th class="check-col"></th><th>#</th><th>单词</th><th>翻译</th><th>级别</th><th>词性</th><th>使用场景</th><th>词组 / 例句</th><th>状态</th><th></th></tr></thead>
    <tbody><tr v-for="v in page.items" :key="v.id" :class="{selected:selectedMap.has(v.id)}"><td><input type="checkbox" :checked="selectedMap.has(v.id)" @change="toggle(v)" /></td><td class="muted order-cell">{{v.learning_order}}</td><td><strong class="word">{{v.word}}</strong><small>{{v.priority}}</small></td><td class="meaning-cell"><strong>{{v.meaning_zh||v.learning_note_zh||'待补全'}}</strong><small v-if="v.meaning_th">{{v.meaning_th}}</small></td><td><span class="pill level-pill">{{v.oxford_level||'—'}}</span></td><td>{{v.part_of_speech}}</td><td><strong>{{v.usage_scene_major}}</strong><small>{{v.usage_scene_sub}}</small></td><td><div>{{v.phrase}}</div><small>{{v.example_sentence}}</small></td><td><span v-if="archived" class="status archived-status">已学</span><span v-else class="status" :class="v.enrichment_status">{{v.sense_count}} 义 · {{v.enrichment_status}}</span></td><td class="row-actions"><button class="btn text" @click="openDetail(v.id)">详情</button><button class="btn mini" :class="archived?'ghost':'success-soft'" @click="setArchived(v,!archived)">{{archived?'移回':'归档'}}</button></td></tr></tbody></table>
    <div class="pagination"><span>共 {{page.total}} 条 · 每页 {{query.limit}} 条</span><button class="btn ghost" :disabled="currentPage<=1" @click="changePage(-1)">上一页</button><b>{{currentPage}} / {{totalPages}}</b><button class="btn ghost" :disabled="currentPage>=totalPages" @click="changePage(1)">下一页</button></div>
  </section>

  <AppModal v-if="showPageArchiveConfirm" :title="archived?'确认移回当前页':'确认完成当前页学习'" @close="showPageArchiveConfirm=false">
    <div class="confirm-panel">
      <div class="confirm-icon">{{archived?'↩':'✓'}}</div>
      <div>
        <h3>{{archived?'将当前页词汇移回学习词库？':'将当前页标记为已学习？'}}</h3>
        <p>本次将处理当前筛选结果第 <strong>{{currentPage}}</strong> 页的 <strong>{{page.items.length}}</strong> 个词汇。</p>
        <p class="muted">{{archived?'移回后，这些词会重新出现在“词汇学习”中。':'归档后，这些词会进入“已学词汇”，并保持原始学习顺序。'}}</p>
      </div>
    </div>
    <template #footer>
      <button class="btn ghost" :disabled="busy" @click="showPageArchiveConfirm=false">取消</button>
      <button class="btn" :class="archived?'secondary':'primary'" :disabled="busy" @click="confirmPageArchive">{{busy?'处理中…':(archived?'确认移回':'确认学习完成')}}</button>
    </template>
  </AppModal>

  <AppModal v-if="detail" :title="detail.word" wide @close="detail=null">
    <div class="meaning-first"><label>翻译（中文 / ไทย）</label><strong>{{detail.meaning_zh||detail.learning_note_zh||'待补全'}}</strong><small v-if="detail.meaning_th">{{detail.meaning_th}}</small></div><div class="detail-grid"><div><label>English phrase</label><p>{{detail.phrase||'—'}}</p></div><div><label>Example</label><p>{{detail.example_sentence||'—'}}</p></div><div><label>Usage scene</label><p>{{detail.usage_scene_major}} · {{detail.usage_scene_sub}}</p></div><div><label>中文学习提示</label><p>{{detail.learning_note_zh||'—'}}</p></div><div><label>Listening note</label><p>{{detail.listening_note_zh||'—'}}</p></div><div><label>学习状态</label><p>{{detail.archived?'已学习并归档':'学习中'}}</p></div></div>
    <h3 class="section-title">English meanings</h3><div v-if="!detail.senses?.length" class="empty">这个词还没有补全英文词义。选择它后使用“补全词义”。</div>
    <article v-for="s in detail.senses" :key="s.sense_order" class="sense-card"><header><b>{{s.sense_order}}. {{s.part_of_speech}}</b><span class="pill">{{s.importance}}</span><span class="pill">{{s.register}}</span></header><h4>{{s.definition_en}}</h4><p>{{s.usage_context_en}}</p><p v-if="s.grammar_pattern"><b>Pattern:</b> {{s.grammar_pattern}}</p><p v-if="s.common_collocations?.length"><b>Collocations:</b> {{s.common_collocations.join(', ')}}</p><blockquote v-for="e in s.examples" :key="e">{{e}}</blockquote><p v-if="s.caution_en" class="caution"><b>Be careful:</b> {{s.caution_en}}</p></article>
  </AppModal>

  <AppModal v-if="showEnrichment" title="词义补全" wide @close="showEnrichment=false">
    <div class="two-columns"><div><label>1. 复制到 ChatGPT</label><textarea class="code-area tall" readonly :value="enrichmentPrompt"></textarea><button class="btn secondary" @click="copyText(enrichmentPrompt)">复制 Prompt</button></div><div><label>2. 粘贴 ChatGPT 返回的 JSON</label><textarea v-model="enrichmentJSON" class="code-area tall" placeholder="只粘贴 JSON"></textarea><button class="btn primary" :disabled="!enrichmentJSON.trim()||enrichmentBusy" @click="importEnrichment">校验并导入</button></div></div>
  </AppModal>
</template>

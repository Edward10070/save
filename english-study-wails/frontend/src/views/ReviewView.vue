<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type ReviewExercise, type Vocabulary } from '../api/app'

const emit=defineEmits<{generate:[Vocabulary[]];changed:[]}>()
const tab=ref<'article'|'practice'>('article')
const reviewCount=ref(15)
const reviewWords=ref<Vocabulary[]>([])
const practiceCount=ref(1)
const practiceWords=ref<Vocabulary[]>([])
const exerciseType=ref<'translation'|'sentence'>('translation')
const exercise=ref<ReviewExercise|null>(null)
const questionJSON=ref('')
const answer=ref('')
const evaluationJSON=ref('')
const history=ref<ReviewExercise[]>([])
const busy=ref(false)
const message=ref('')
const error=ref('')

const reviewWordText=computed(()=>reviewWords.value.map(x=>x.prompt_word).join(', '))
const practiceWordText=computed(()=>practiceWords.value.map(x=>x.prompt_word).join(', '))

function archivedQuery(limit:number){return {search:'',oxford_level:'',usage_scene_major:'',priority:'',learning_status:'',enrichment_status:'',archived:true,limit,offset:0}}
async function drawReviewWords(){reviewCount.value=Math.min(200,Math.max(1,Number(reviewCount.value)||15));busy.value=true;error.value='';try{reviewWords.value=await api.SelectWords(archivedQuery(reviewCount.value),reviewCount.value,true);if(!reviewWords.value.length)error.value='归档词汇为空，请先在词汇页完成学习并归档。';else message.value=`已从归档中随机抽取 ${reviewWords.value.length} 个词`}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function drawPracticeWords(){practiceCount.value=Math.min(5,Math.max(1,Number(practiceCount.value)||1));busy.value=true;error.value='';try{practiceWords.value=await api.SelectWords(archivedQuery(practiceCount.value),practiceCount.value,true);exercise.value=null;questionJSON.value='';answer.value='';evaluationJSON.value='';if(!practiceWords.value.length)error.value='归档词汇为空，请先归档学过的词。'}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function copy(text:string,label='内容'){try{await navigator.clipboard.writeText(text);message.value=`${label}已复制`}catch(e:any){error.value=`复制失败：${String(e)}`}}
async function createExercise(){if(!practiceWords.value.length)await drawPracticeWords();if(!practiceWords.value.length)return;busy.value=true;error.value='';try{exercise.value=await api.BuildReviewExercisePrompt(practiceWords.value.map(x=>x.id),exerciseType.value);questionJSON.value='';answer.value='';evaluationJSON.value='';message.value='出题 Prompt 已生成';await loadHistory()}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function importQuestion(){if(!exercise.value)return;busy.value=true;error.value='';try{exercise.value=await api.ImportReviewQuestionJSON(exercise.value.request_code,questionJSON.value);message.value='题目已导入，现在可以作答';await loadHistory()}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function buildGrading(){if(!exercise.value)return;busy.value=true;error.value='';try{exercise.value=await api.BuildReviewGradingPrompt(exercise.value.request_code,answer.value);message.value='评分 Prompt 已生成';await loadHistory()}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function importEvaluation(){if(!exercise.value)return;const code=exercise.value.request_code;busy.value=true;error.value='';try{const result=await api.ImportReviewEvaluationJSON(code,evaluationJSON.value);exercise.value=result;message.value=`评分已导入：${result.evaluation?.score||0} 分`;await loadHistory();emit('changed')}catch(e:any){error.value=String(e)}finally{busy.value=false}}
async function loadHistory(){try{history.value=await api.ListReviewExercises(30)}catch(e:any){error.value=String(e)}}
function openHistory(item:ReviewExercise){exercise.value=item;practiceWords.value=[];answer.value=item.user_answer||'';questionJSON.value='';evaluationJSON.value='';tab.value='practice'}
async function deleteHistory(item:ReviewExercise){if(!window.confirm('确定删除这条练习记录吗？'))return;try{await api.DeleteReviewExercise(item.id);if(exercise.value?.id===item.id)exercise.value=null;await loadHistory();message.value='练习记录已删除'}catch(e:any){error.value=String(e)}}
function goGenerate(){if(!reviewWords.value.length){error.value='请先随机抽取复习词汇';return}emit('generate',reviewWords.value)}
onMounted(loadHistory)
</script>

<template>
  <section class="page-header hero-header review-hero">
    <div><p class="eyebrow">SMART REVIEW</p><h1>复习中心</h1><p>从已学词汇中随机抽取，生成复习文章，或者让 ChatGPT 当老师批改翻译和造句。</p></div>
  </section>
  <div v-if="message" class="alert success" @click="message=''">{{message}}</div><div v-if="error" class="alert error pre" @click="error=''">{{error}}</div>

  <div class="segmented-tabs"><button :class="{active:tab==='article'}" @click="tab='article'">复习文章与听力</button><button :class="{active:tab==='practice'}" @click="tab='practice'">翻译与造句批改</button></div>

  <template v-if="tab==='article'">
    <section class="review-dashboard-grid">
      <article class="card review-action-card gradient-card">
        <span class="card-icon">↻</span><div><p class="eyebrow">RANDOM FROM ARCHIVE</p><h2>随机抽取已学词汇</h2><p>词汇只来自归档，最多一次抽取 200 个。</p></div>
        <div class="review-count-row"><input v-model.number="reviewCount" type="number" min="1" max="200" /><button class="btn primary" :disabled="busy" @click="drawReviewWords">随机抽取</button></div>
      </article>
      <article class="card review-action-card">
        <span class="card-icon warm">✦</span><div><p class="eyebrow">REVIEW ARTICLE</p><h2>生成复习文章</h2><p>文章会单独进入“复习文章”库，可以继续上传音频做听力。</p></div>
        <button class="btn primary full" :disabled="!reviewWords.length" @click="goGenerate">用这批词生成复习文章</button>
      </article>
    </section>
    <section class="card selected-review-card">
      <div class="card-title"><div><span>SELECTED</span><h2>本轮复习词汇 · {{reviewWords.length}}</h2></div><div class="inline-actions"><button class="btn ghost" :disabled="!reviewWords.length" @click="copy(reviewWordText,'词汇')">复制词汇</button><button class="btn text" :disabled="!reviewWords.length" @click="reviewWords=[]">清空</button></div></div>
      <div v-if="!reviewWords.length" class="empty compact">点击“随机抽取”，系统会从已学词汇归档中选词。</div>
      <div v-else class="word-chip-cloud"><span v-for="w in reviewWords" :key="w.id"><b>{{w.prompt_word}}</b><small>{{w.meaning_zh}}</small></span></div>
    </section>
  </template>

  <template v-else>
    <section class="practice-layout">
      <div class="practice-main">
        <section class="card practice-setup">
          <div class="card-title"><div><span>STEP 0</span><h2>选择练习方式</h2></div></div>
          <div class="practice-options"><label :class="{active:exerciseType==='translation'}"><input v-model="exerciseType" type="radio" value="translation" /><b>中译英</b><small>ChatGPT 给中文题目，你翻译成自然英文</small></label><label :class="{active:exerciseType==='sentence'}"><input v-model="exerciseType" type="radio" value="sentence" /><b>英文造句</b><small>根据情境使用指定词汇完成英文句子</small></label></div>
          <div class="review-count-row"><label>使用词数<input v-model.number="practiceCount" type="number" min="1" max="5" /></label><button class="btn ghost" @click="drawPracticeWords">随机换词</button><button class="btn primary" :disabled="busy" @click="createExercise">生成出题 Prompt</button></div>
          <div v-if="practiceWords.length" class="word-chip-cloud compact-cloud"><span v-for="w in practiceWords" :key="w.id"><b>{{w.prompt_word}}</b><small>{{w.meaning_zh}}</small></span></div>
        </section>

        <section v-if="exercise" class="workflow-grid review-workflow">
          <div class="card"><div class="card-title"><div><span>STEP 1</span><h2>让 ChatGPT 出题</h2></div><button class="btn secondary" @click="copy(exercise.creation_prompt,'出题 Prompt')">复制 Prompt</button></div><p class="muted">请求编号：{{exercise.request_code}}</p><textarea class="code-area medium" readonly :value="exercise.creation_prompt"></textarea><label>粘贴出题 JSON</label><textarea v-model="questionJSON" class="code-area short" placeholder="粘贴 ChatGPT 返回的 review_exercise_result JSON"></textarea><button class="btn primary full" :disabled="!questionJSON.trim()" @click="importQuestion">导入题目</button></div>

          <div v-if="exercise.question?.question_zh" class="card exercise-paper"><div class="card-title"><div><span>STEP 2</span><h2>完成题目</h2></div></div><div class="question-box"><p>{{exercise.question.instruction_zh}}</p><h3>{{exercise.question.question_zh}}</h3><small v-if="exercise.question.scenario_en">Scenario: {{exercise.question.scenario_en}}</small><div class="required-words">必须使用：<b v-for="w in exercise.words" :key="w">{{w}}</b></div></div><label>你的英文答案</label><textarea v-model="answer" class="answer-area" placeholder="Write your answer in English..."></textarea><button class="btn primary full" :disabled="!answer.trim()" @click="buildGrading">生成评分 Prompt</button></div>

          <div v-if="exercise.grading_prompt" class="card"><div class="card-title"><div><span>STEP 3</span><h2>让 ChatGPT 评分</h2></div><button class="btn secondary" @click="copy(exercise.grading_prompt,'评分 Prompt')">复制评分 Prompt</button></div><textarea class="code-area medium" readonly :value="exercise.grading_prompt"></textarea><label>粘贴评分 JSON</label><textarea v-model="evaluationJSON" class="code-area short" placeholder="粘贴 review_evaluation_result JSON"></textarea><button class="btn primary full" :disabled="!evaluationJSON.trim()" @click="importEvaluation">导入评分与解释</button></div>

          <div v-if="exercise.evaluation" class="card evaluation-card"><div class="score-ring" :style="{background:`conic-gradient(#3157d5 0 ${exercise.evaluation.score}%, #e9edf5 ${exercise.evaluation.score}% 100%)`}"><strong>{{exercise.evaluation.score}}</strong><span>/ 100</span></div><div class="evaluation-summary"><span class="pill">{{exercise.evaluation.level}}</span><h2>{{exercise.evaluation.verdict_zh}}</h2><p>{{exercise.evaluation.feedback_zh}}</p></div><div class="evaluation-section"><label>推荐答案</label><blockquote>{{exercise.evaluation.corrected_answer}}</blockquote></div><div class="evaluation-section"><label>详细解释</label><p>{{exercise.evaluation.explanation_zh}}</p><p class="english-note">{{exercise.evaluation.explanation_en}}</p></div><div v-if="exercise.evaluation.grammar_issues?.length" class="evaluation-section"><label>语法问题</label><ul><li v-for="x in exercise.evaluation.grammar_issues" :key="x">{{x}}</li></ul></div><div v-if="exercise.evaluation.natural_expressions?.length" class="evaluation-section"><label>更自然的表达</label><ul><li v-for="x in exercise.evaluation.natural_expressions" :key="x">{{x}}</li></ul></div><div class="vocab-feedback"><article v-for="v in exercise.evaluation.vocabulary_feedback" :key="v.word"><header><b>{{v.word}}</b><span :class="v.natural?'good':'warn'">{{v.used?(v.natural?'自然':'需改进'):'未使用'}}</span></header><p>{{v.feedback_zh}}</p><blockquote>{{v.better_usage}}</blockquote></article></div></div>
        </section>
      </div>

      <aside class="card practice-history"><div class="card-title"><div><span>HISTORY</span><h2>练习记录</h2></div></div><div v-if="!history.length" class="empty compact">暂无练习记录</div><button v-for="item in history" :key="item.id" :class="{active:exercise?.id===item.id}" @click="openHistory(item)"><div><strong>{{item.exercise_type==='translation'?'中译英':'英文造句'}}</strong><span>{{item.words.join(', ')}}</span><small>{{item.created_at?.slice(0,16).replace('T',' ')}}</small></div><em v-if="item.evaluation">{{item.evaluation.score}} 分</em><i @click.stop="deleteHistory(item)">×</i></button></aside>
    </section>
  </template>
</template>

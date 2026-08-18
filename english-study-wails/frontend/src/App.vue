<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type Vocabulary } from './api/app'
import VocabularyView from './views/VocabularyView.vue'
import GenerateView from './views/GenerateView.vue'
import ArticlesView from './views/ArticlesView.vue'
import ReviewView from './views/ReviewView.vue'
import SettingsView from './views/SettingsView.vue'

type Page='vocabulary'|'vocabArchive'|'generate'|'studyArticles'|'review'|'reviewArticles'|'articleArchive'|'settings'
const page=ref<Page>('vocabulary')
const selected=ref<Vocabulary[]>([])
const selectionPurpose=ref<'study'|'review'>('study')
const appInfo=ref<any>(null)
const error=ref('')
const selectedCount=computed(()=>selected.value.length)

async function refreshInfo(){try{appInfo.value=await api.GetAppInfo();error.value=''}catch(e:any){error.value=String(e)}}
function updateStudySelection(words:Vocabulary[]){selected.value=words;selectionPurpose.value='study'}
function updateReviewSelection(words:Vocabulary[]){selected.value=words;selectionPurpose.value='review'}
function goStudyGenerate(){selectionPurpose.value='study';page.value='generate'}
function goSelectedReviewGenerate(){selectionPurpose.value='review';page.value='generate'}
function goReviewGenerate(words:Vocabulary[]){selected.value=words;selectionPurpose.value='review';page.value='generate'}
function afterArticle(purpose:'study'|'review'){page.value=purpose==='review'?'reviewArticles':'studyArticles';refreshInfo()}
onMounted(refreshInfo)
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar">
      <div class="brand"><span class="brand-mark">E</span><div><strong>English Study</strong><small>Local Learning Studio</small></div></div>
      <nav>
        <p class="nav-group">学习</p>
        <button :class="{active:page==='vocabulary'}" @click="page='vocabulary'"><span>Aa</span>词汇学习</button>
        <button :class="{active:page==='vocabArchive'}" @click="page='vocabArchive'"><span>✓</span>已学词汇 <b v-if="appInfo">{{appInfo.dashboard.archived_vocabulary_count}}</b></button>
        <button :class="{active:page==='generate'&&selectionPurpose==='study'}" @click="selectionPurpose='study';page='generate'"><span>✦</span>生成学习文章 <b v-if="selectionPurpose==='study'&&selectedCount">{{selectedCount}}</b></button>
        <button :class="{active:page==='studyArticles'}" @click="page='studyArticles'"><span>▤</span>学习文章</button>
        <p class="nav-group">复习</p>
        <button :class="{active:page==='review'}" @click="page='review'"><span>↻</span>复习中心</button>
        <button :class="{active:page==='generate'&&selectionPurpose==='review'}" @click="selectionPurpose='review';page='generate'"><span>✧</span>生成复习文章 <b v-if="selectionPurpose==='review'&&selectedCount">{{selectedCount}}</b></button>
        <button :class="{active:page==='reviewArticles'}" @click="page='reviewArticles'"><span>♪</span>复习文章</button>
        <p class="nav-group">管理</p>
        <button :class="{active:page==='articleArchive'}" @click="page='articleArchive'"><span>▣</span>文章归档</button>
        <button :class="{active:page==='settings'}" @click="page='settings'"><span>⚙</span>数据与设置</button>
      </nav>
      <div class="sidebar-stats" v-if="appInfo">
        <div><span>总词汇</span><strong>{{appInfo.dashboard.vocabulary_count}}</strong></div>
        <div><span>已学词汇</span><strong>{{appInfo.dashboard.archived_vocabulary_count}}</strong></div>
        <div><span>学习文章</span><strong>{{appInfo.dashboard.study_article_count}}</strong></div>
        <div><span>复习文章</span><strong>{{appInfo.dashboard.review_article_count}}</strong></div>
        <div><span>已评分练习</span><strong>{{appInfo.dashboard.practice_count}}</strong></div>
      </div>
    </aside>
    <main class="main-panel">
      <div v-if="error" class="alert error">{{error}}</div>
      <VocabularyView v-if="page==='vocabulary'" :selected="selectionPurpose==='study'?selected:[]" :archived="false" @selection="updateStudySelection" @generate="goStudyGenerate" @changed="refreshInfo" />
      <VocabularyView v-else-if="page==='vocabArchive'" :selected="selectionPurpose==='review'?selected:[]" :archived="true" @selection="updateReviewSelection" @generate="goSelectedReviewGenerate" @changed="refreshInfo" />
      <GenerateView v-else-if="page==='generate'" :selected="selected" :purpose="selectionPurpose" @articles="afterArticle" />
      <ArticlesView v-else-if="page==='studyArticles'" purpose="study" :archived="false" @changed="refreshInfo" />
      <ReviewView v-else-if="page==='review'" @generate="goReviewGenerate" @changed="refreshInfo" />
      <ArticlesView v-else-if="page==='reviewArticles'" purpose="review" :archived="false" @changed="refreshInfo" />
      <ArticlesView v-else-if="page==='articleArchive'" purpose="all" :archived="true" @changed="refreshInfo" />
      <SettingsView v-else :info="appInfo" @changed="refreshInfo" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { api } from '../api/app'
const props=defineProps<{info:any}>();const emit=defineEmits<{changed:[]}>();const busy=ref(false);const message=ref('');const error=ref('')
async function run(fn:()=>Promise<any>,success:(r:any)=>string){busy.value=true;error.value='';try{const r=await fn();message.value=success(r);emit('changed')}catch(e:any){error.value=String(e)}finally{busy.value=false}}
</script>
<template>
  <section class="page-header"><div><p class="eyebrow">LOCAL DATA</p><h1>数据与设置</h1><p>程序是壳子；数据库、词表和音频都可以独立替换或备份。</p></div></section>
  <div v-if="message" class="alert success" @click="message=''">{{message}}</div><div v-if="error" class="alert error pre" @click="error=''">{{error}}</div>
  <section class="settings-grid">
    <div class="card"><h2>当前数据</h2><dl v-if="info"><dt>程序版本</dt><dd>{{info.version}}</dd><dt>数据目录</dt><dd class="path">{{info.data_dir}}</dd><dt>SQLite</dt><dd class="path">{{info.database}}</dd><dt>默认词表</dt><dd class="path">{{info.source_file}}</dd><dt>总词汇</dt><dd>{{info.dashboard.vocabulary_count}}</dd><dt>已学词汇</dt><dd>{{info.dashboard.archived_vocabulary_count}}</dd><dt>学习文章</dt><dd>{{info.dashboard.study_article_count}}</dd><dt>复习文章</dt><dd>{{info.dashboard.review_article_count}}</dd><dt>文章归档</dt><dd>{{info.dashboard.archived_count}}</dd><dt>标记已学文章</dt><dd>{{info.dashboard.studied_count}}</dd><dt>已评分练习</dt><dd>{{info.dashboard.practice_count}}</dd><dt>音频</dt><dd>{{info.dashboard.audio_count}}</dd></dl></div>
    <div class="card"><h2>词表</h2><p>替换 `data/source/words.xlsx` 后，可以重新载入；也可以从文件选择新的 XLSX/CSV。</p><div class="stack"><button class="btn secondary" :disabled="busy" @click="run(()=>api.ReloadDefaultVocabulary(),n=>`已重新载入 ${n} 个词`) ">重新读取默认 words.xlsx</button><button class="btn secondary" :disabled="busy" @click="run(()=>api.ImportVocabularyFile(true),n=>`已替换并导入 ${n} 个词`) ">选择其他词表并替换</button></div><p class="caution">替换词表会清空旧词汇及其英文词义；已经导入的文章会受到外键保护，正式使用后建议优先备份。</p></div>
    <div class="card"><h2>完整数据包</h2><p>`.study` 文件包含 SQLite、音频和源词表，可以复制到另一台机器。</p><div class="stack"><button class="btn primary" :disabled="busy" @click="run(()=>api.ExportBackup(),p=>`已导出：${p}`)">导出 .study 数据包</button><button class="btn secondary" :disabled="busy" @click="run(()=>api.ImportBackup(),p=>`已从数据包恢复：${p}`)">导入并恢复数据包</button></div><p class="caution">恢复会替换当前数据库和音频，请先导出备份。</p></div>
    <div class="card"><h2>推荐使用方式</h2><pre>EnglishStudy.exe
└── data/
    ├── study.db
    ├── source/words.xlsx
    └── audio/</pre><p>Windows 便携版默认读取 EXE 旁边的 data。macOS 默认使用用户目录中的 EnglishStudyData。</p></div>
  </section>
</template>

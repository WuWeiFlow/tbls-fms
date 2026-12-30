<script setup>
import {reactive,ref,nextTick,onMounted} from 'vue'
import ConnectionDialog from './ConnectionDialog.vue'
import {Database,FolderOpen,FileCog,RefreshCw,PlugZap,Play,Square,BookOpen,FileSpreadsheet,Network,Terminal,Trash2,SlidersHorizontal,Folder,Check,FileText,ScrollText,PenLine,ChevronRight,CircleAlert,LoaderCircle} from 'lucide-vue-next'

const api=window.go.main.App
const s=reactive({}),busy=ref(''),status=ref('等待操作'),tone=ref(''),logs=ref([]),panel=ref()
const editing=ref(false)
async function saved(path){
 editing.value=false
 s.env=path
 log('数据库连接已保存。','ok')
 await refresh(false)
}
const rows=[['config','文档规则',FileCog],['output','输出目录',Folder]]
const formats=[['docs','数据库文档','Markdown · JSON',BookOpen],['excel','数据字典','Excel · XLSX',FileSpreadsheet]]
const flags=[['er','完整 ER 图'],['compact','简化 ER 图'],['modules','模块视图'],['fresh','归档后重建']]
function log(text,type=''){
 logs.value.push({time:new Date().toTimeString().slice(0,8),text,type})
 if(logs.value.length>400)logs.value.shift()
 nextTick(()=>{if(panel.value)panel.value.scrollTop=panel.value.scrollHeight})
}
function fail(e){status.value='操作失败';tone.value='error';log(String(e),'error')}
async function refresh(reset=true){
 try{
 const info=await api.Inspect(s)
 if(reset)Object.assign(s,info)
 else Object.assign(s,{target:info.target,issue:info.issue})
 status.value=s.issue?'待配置':'就绪';tone.value=s.issue?'warn':''
 log(s.issue||'已读取配置，可以测试连接或生成文档。',s.issue?'warn':'')
 }catch(e){fail(e)}
}
async function pick(key){
 try{const path=await api.Choose(key)
 if(!path)return
 s[key]=path
 if(key!=='output')await refresh(key==='config')
 else log('输出目录已更新。')
 }catch(e){fail(e)}
}
async function open(kind,path){try{await api.Open(kind,path)}catch(e){log(String(e),'error')}}
async function run(check){
 busy.value=check?'check':'run'
 tone.value=''
 status.value=check?'测试中':'生成中'
 try{
 if(!check){
  const info=await api.Inspect(s)
  s.target=info.target;s.issue=info.issue
  if(s.issue)throw s.issue
 }
 await api.Run(s,check)
 status.value=check?'连接成功':'生成完成'
 tone.value='ok'
 log(check?'连接测试通过。':'已生成至 '+s.output,'ok')
 }catch(e){fail(e)}finally{busy.value=''}
}
onMounted(async()=>{
 window.runtime.EventsOn('log',line=>log(line,line.startsWith('警告')?'warn':''))
 Object.assign(s,await api.Defaults(),{docs:true,excel:true})
 await refresh()
})
</script>
<template>
<header>
 <div class="brand"><Database :size="24"/></div>
 <h1>FMS <b>DBDoc</b></h1><i></i><span>数据库文档生成工具</span>
 <button class="reload" :disabled="!!busy" @click="refresh()" title="从文件重新加载规则和输出目录"><RefreshCw/>重新加载</button>
</header>
<main>
 <section class="left">
  <article>
   <h2><ScrollText/>连接与配置</h2>
   <fieldset :disabled="!!busy">
   <div class="row">
    <label>数据库连接</label>
    <button class="path" @click="editing=true" :title="s.target||'配置数据库连接'"><Database/><span>{{s.target||'配置数据库连接'}}</span>配置</button>
    <button class="icon" title="配置数据库连接" @click="editing=true"><PenLine/></button>
   </div>
   <div class="row" v-for="[key,label,icon] of rows" :key="key">
    <label>{{label}}</label>
    <button class="path" @click="pick(key)" :title="s[key]"><component :is="icon"/><span>{{s[key]||'选择路径'}}</span><FolderOpen/></button>
    <button class="icon" :title="key==='output'?'打开输出目录':'用记事本编辑'" @click="open(key==='output'?'folder':'edit',s[key])"><component :is="key==='output'?ChevronRight:PenLine"/></button>
   </div>
   <div class="target" :class="{warning:s.issue}"><component :is="s.issue?CircleAlert:FileText"/><span :title="s.issue||s.env">{{s.issue||s.env}}</span>
   <button @click="run(true)"><PlugZap/>测试连接</button></div>
   </fieldset>
  </article>
  <article class="options">
   <h2><SlidersHorizontal/>生成选项</h2>
   <fieldset :disabled="!!busy">
    <div class="formats">
     <button v-for="[key,title,desc,icon] of formats" :key="key" :class="{selected:s[key]}" :aria-pressed="s[key]" @click="s[key]=!s[key]">
      <component :is="icon"/><div>{{title}}<small>{{desc}}</small></div><span class="box"><Check v-if="s[key]"/></span>
     </button>
    </div>
    <div class="checks">
    <label v-for="[key,title] of flags" :key="key" :title="key==='fresh'?'将原文档目录重命名为带时间的备份，再换入新文档':''">
     <input type="checkbox" v-model="s[key]" :disabled="!s.docs||(key==='compact'&&!s.er)">{{title}}
    </label>
    </div>
    <small>{{s.docs&&s.fresh?'原目录将保留为带时间戳的备份。':'同名文件将被覆盖，其他文件保留。'}}</small>
   </fieldset>
  </article>
 </section>
 <article class="logs">
  <h2><Terminal/>运行日志<button class="icon" @click="logs=[]" title="清空日志"><Trash2/></button></h2>
  <div class="console" ref="panel">
   <div v-for="(l,index) of logs" :key="index" :class="l.type"><time>{{l.time}}</time><span>{{l.text}}</span></div>
  </div>
  <div class="state" :class="tone"><LoaderCircle class="spin" v-if="busy"/><em v-else/>{{status}}<small>最近 {{logs.length}} 条</small></div>
 </article>
</main>
<footer>
 <button @click="open('file',s.output+'\\README.md')" :disabled="!!busy"><FileText/>打开文档</button>
 <button @click="open('folder',s.output)" :disabled="!!busy"><FolderOpen/>打开目录</button>
 <button v-if="busy" class="primary" @click="api.Stop()"><Square/>停止任务</button>
 <button v-else class="primary" @click="run(false)" :disabled="!s.docs&&!s.excel"><Play fill="currentColor"/>开始生成</button>
</footer>
<ConnectionDialog v-if="editing" :settings="s" @saved="saved" @close="editing=false"/>
</template>

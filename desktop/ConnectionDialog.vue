<script setup>
import {ref,onMounted} from 'vue'
import {Database,Eye,EyeOff,FolderOpen,PlugZap,ChevronRight} from 'lucide-vue-next'

const api=window.go.main.App
const props=defineProps(['settings'])
const emit=defineEmits(['close','saved'])
const dialog=ref(), path=ref(props.settings.env), form=ref(), visible=ref(false)
const pending=ref(''), error=ref(''), tested=ref(false), advanced=ref(false)
let previous
const types=[
 ['mysql','MySQL','3306',['my']],['mariadb','MariaDB','3306',['maria']],
 ['postgres','PostgreSQL','5432',['pg','postgresql']],['sqlserver','SQL Server','1433',['mssql']]
]
function engine(scheme){return types.find(([key,,,aliases])=>key===scheme||aliases.includes(scheme))}
function changeType(event){
 const type=engine(event.target.value)
 form.value.Scheme=type[0]
 form.value.Port=type[2]
}
function reset(){error.value='';tested.value=false}
async function action(name,task){
 reset()
 pending.value=name
 try{await task()}catch(e){error.value=String(e)}finally{pending.value=''}
}
async function load(file){
 if(!file)return
 const data=await api.LoadConnection(file)
 previous=null
 path.value=file
 form.value=data
 visible.value=false
 advanced.value=!!data.Query || !data.Scheme
}
async function toggle(){
 const c=form.value
 let next
 if(c.Scheme){
  previous=c
  next={Raw:c.Host && c.Username && c.Database ? await api.EncodeConnection(c) : ''}
 }else{
  next=!c.Raw.trim() && previous ? previous : await api.DecodeConnection(c.Raw.trim())
  if(!next.Scheme)throw '当前 DSN 无法用表单表示，请使用自定义 DSN。'
 }
 visible.value=false
 form.value=next
}
async function test(){
 await api.TestConnection({...props.settings,env:path.value},form.value)
 tested.value=true
}
async function save(){
 await api.SaveConnection(path.value,form.value)
 emit('saved',path.value)
}
onMounted(()=>{
 dialog.value.showModal()
 action('load',()=>load(path.value))
})
</script>

<template>
 <dialog ref="dialog" aria-labelledby="connectionTitle" @cancel.prevent="!pending && emit('close')">
  <h2 id="connectionTitle"><Database/>数据库连接</h2>
  <fieldset :disabled="!!pending" @input="reset">
   <template v-if="form">
    <div v-if="form.Scheme" class="fields">
     <label>数据库类型<select :value="engine(form.Scheme)[0]" @change="changeType">
      <option v-for="[key,name] in types" :value="key" :key="key">{{name}}</option>
     </select></label>
     <label>数据库名称<input v-model="form.Database" placeholder="例如 fms"></label>
     <label>主机地址<input v-model.trim="form.Host" placeholder="主机名或 IP 地址"></label>
     <label>端口<input v-model.trim="form.Port" inputmode="numeric" placeholder="默认端口"></label>
     <label>用户名<input v-model="form.Username" autocomplete="off"></label>
     <label>密码<div class="secret">
      <input v-model="form.Password" :type="visible?'text':'password'" autocomplete="new-password" placeholder="可留空">
      <button class="icon" :title="visible?'隐藏密码':'显示密码'" @click="visible=!visible"><component :is="visible?EyeOff:Eye"/></button>
     </div></label>
    </div>
    <label v-else>自定义 DSN<div class="secret">
     <input v-model="form.Raw" :type="visible?'text':'password'" autocomplete="new-password" placeholder="输入完整连接地址">
     <button class="icon" :title="visible?'隐藏 DSN':'显示 DSN'" @click="visible=!visible"><component :is="visible?EyeOff:Eye"/></button>
    </div></label>
    <button class="link" :aria-expanded="advanced" @click="advanced=!advanced"><ChevronRight :style="{transform:advanced?'rotate(90deg)':''}"/>高级设置</button>
   </template>
   <div v-if="advanced || !form" class="advanced">
    <label v-if="form?.Scheme">连接参数（URL 编码，不含 ?）<input v-model="form.Query" placeholder="例如 charset=utf8mb4"></label>
    <div class="row">
     <button class="path" :title="path" @click="action('load',async()=>load(await api.Choose('env')))"><FolderOpen/><span>{{path}}</span></button>
     <button v-if="form" @click="action('toggle',toggle)">{{form.Scheme?'编辑 DSN':'切换到表单'}}</button>
    </div>
   </div>
  </fieldset>
  <div class="feedback" aria-live="polite">
   <span v-if="error" class="error">{{error}}</span>
   <span v-else-if="tested" class="ok">连接测试通过。</span>
   <span v-else-if="pending==='test'">正在验证连接和登录信息…</span>
   <span v-else :title="path">保存会将连接信息以明文写入 {{path}}</span>
  </div>
  <div class="actions">
   <button v-if="pending==='test'" @click="api.Stop()">停止测试</button>
   <button v-else :disabled="!!pending||!form" @click="action('test',test)"><PlugZap/>测试连接</button>
   <button :disabled="!!pending" @click="emit('close')">取消</button>
   <button class="primary" :disabled="!!pending||!form" @click="action('save',save)">保存</button>
  </div>
 </dialog>
</template>

<style scoped>
dialog{width:540px;border:0;border-radius:16px;color:inherit;padding:24px;box-shadow:0 18px 64px #10285533;max-height:94vh}
dialog::backdrop{background:#12274566}
.fields{display:grid;grid-template-columns:1fr 1fr;gap:15px 18px}
label{display:block;font-size:13px;color:#465670;min-width:0}
input,select{display:block;width:100%;height:38px;font:inherit;border:1px solid #d6deea;border-radius:7px;padding:0 10px;margin-top:6px;background:white;color:#192942}
input:focus,select:focus{outline:2px solid #a3c2ff;border-color:var(--accent)}
.secret{position:relative}
.secret input{padding-right:38px}
.secret button{position:absolute;right:4px;top:4px}
.link{color:var(--accent);padding:0;border:none;font-size:13px;margin-top:10px}
.advanced{display:grid;gap:12px}
.row{margin:0}
.feedback{margin:10px 0 16px;font-size:12px;color:var(--muted);overflow-wrap:anywhere;user-select:text}
.actions{display:flex;gap:10px;border-top:1px solid var(--line);padding-top:16px}
.actions button:first-child{margin-right:auto}
.actions .primary{margin:0;height:38px;width:88px}
</style>

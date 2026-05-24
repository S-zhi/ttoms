package main

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>BToms - AI 算法可视化平台</title>
<style>
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
:root{
  --bg:#0f1117; --panel:#1a1d27; --border:#2a2d3a; --text:#e1e4ed; --muted:#8b8fa7;
  --accent:#6366f1; --accent2:#818cf8; --green:#22c55e; --red:#ef4444; --amber:#f59e0b;
  --radius:8px; --font:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;
}
body{font-family:var(--font);background:var(--bg);color:var(--text);min-height:100vh;display:flex;flex-direction:column}
header{background:var(--panel);border-bottom:1px solid var(--border);padding:16px 24px;display:flex;align-items:center;justify-content:space-between}
header h1{font-size:20px;font-weight:700;background:linear-gradient(135deg,var(--accent),var(--accent2));-webkit-background-clip:text;-webkit-text-fill-color:transparent}
.status-dot{width:8px;height:8px;border-radius:50%;display:inline-block}
.status-dot.online{background:var(--green);box-shadow:0 0 6px var(--green)}
.status-dot.offline{background:var(--red);box-shadow:0 0 6px var(--red)}
main{flex:1;display:grid;grid-template-columns:380px 1fr;gap:16px;padding:16px;overflow:hidden}
.panel{background:var(--panel);border:1px solid var(--border);border-radius:var(--radius);display:flex;flex-direction:column;overflow:hidden}
.panel-header{padding:12px 16px;border-bottom:1px solid var(--border);font-weight:600;font-size:14px;display:flex;align-items:center;gap:8px}
.panel-body{flex:1;overflow-y:auto;padding:12px}
.btn{padding:8px 16px;border-radius:var(--radius);font-size:13px;font-weight:500;cursor:pointer;border:none;transition:all .15s;font-family:var(--font)}
.btn-primary{background:var(--accent);color:#fff}
.btn-primary:hover{background:var(--accent2)}
.btn-danger{background:var(--red);color:#fff;opacity:.9}
.btn-danger:hover{opacity:1}
.btn-sm{padding:4px 10px;font-size:12px}
.btn-ghost{background:transparent;border:1px solid var(--border);color:var(--text)}
.btn-ghost:hover{background:var(--border)}
input,textarea,select{background:#12141c;border:1px solid var(--border);border-radius:6px;color:var(--text);padding:8px 12px;font-family:var(--font);font-size:13px;width:100%;outline:none}
input:focus,textarea:focus,select:focus{border-color:var(--accent)}
textarea{resize:vertical;min-height:80px}
.form-group{margin-bottom:12px}
.form-group label{display:block;font-size:12px;color:var(--muted);margin-bottom:4px}
.card{background:#12141c;border:1px solid var(--border);border-radius:var(--radius);padding:12px;margin-bottom:8px;cursor:pointer;transition:border-color .15s}
.card:hover{border-color:var(--accent)}
.card-title{font-weight:600;font-size:14px;margin-bottom:4px}
.card-meta{font-size:12px;color:var(--muted);display:flex;gap:12px}
.badge{display:inline-block;padding:2px 8px;border-radius:12px;font-size:11px;font-weight:500}
.badge-running{background:rgba(99,102,241,.15);color:var(--accent2)}
.badge-succeeded{background:rgba(34,197,94,.15);color:var(--green)}
.badge-failed{background:rgba(239,68,68,.15);color:var(--red)}
.badge-pending{background:rgba(245,158,11,.15);color:var(--amber)}
.badge-cancelled{background:rgba(139,143,167,.15);color:var(--muted)}
.log-line{padding:4px 0;font-size:12px;border-bottom:1px solid rgba(42,45,58,.5);word-break:break-all}
.log-line .ts{color:var(--muted);margin-right:8px}
.log-line .stage-init{color:#818cf8}
.log-line .stage-define{color:#a78bfa}
.log-line .stage-layout{color:#34d399}
.log-line .stage-code{color:#fbbf24}
.log-line .stage-check{color:#f472b6}
.log-line .stage-done{color:var(--green)}
.log-line .agt-thought{color:#94a3b8}
.log-line .agt-tool{color:#60a5fa}
.log-line .agt-obs{color:#fbbf24}
.detail-section{margin-bottom:20px}
.detail-section h3{font-size:13px;color:var(--muted);text-transform:uppercase;letter-spacing:1px;margin-bottom:8px}
.conv-msg{padding:8px 12px;border-radius:6px;margin-bottom:8px;font-size:13px}
.conv-msg.user{background:rgba(99,102,241,.1);border-left:3px solid var(--accent)}
.conv-msg.assistant{background:rgba(34,197,94,.08);border-left:3px solid var(--green)}
.conv-msg.system{background:rgba(139,143,167,.08);border-left:3px solid var(--muted)}
.conv-msg .conv-role{font-size:11px;color:var(--muted);margin-bottom:4px}
.conv-msg .conv-time{font-size:10px;color:var(--muted)}
code-block{display:block;margin:4px 0;padding:8px 12px;border-radius:6px;font-size:12px;font-family:'JetBrains Mono','Fira Code',monospace;overflow-x:auto;max-height:300px;overflow-y:auto;white-space:pre-wrap;word-break:break-all}
.tabs{display:flex;gap:0;border-bottom:1px solid var(--border);margin-bottom:12px}
.tab{padding:8px 16px;font-size:13px;cursor:pointer;border:none;background:none;color:var(--muted);border-bottom:2px solid transparent;font-family:var(--font)}
.tab.active{color:var(--accent2);border-bottom-color:var(--accent)}
.tab-content{display:none}
.tab-content.active{display:block}
.empty-state{text-align:center;padding:40px 20px;color:var(--muted);font-size:14px}
.empty-state .empty-icon{font-size:40px;margin-bottom:12px}
.slot-item{display:flex;align-items:center;gap:8px;padding:8px 0;border-bottom:1px solid var(--border)}
.slot-item .slot-name{font-size:12px;color:var(--muted);min-width:120px}
.two-col{display:grid;grid-template-columns:1fr 1fr;gap:16px}
pre{margin:0;overflow:auto}
</style>
</head>
<body>
<header>
  <h1>BToms 调试面板</h1>
  <div style="display:flex;align-items:center;gap:8px;font-size:13px;color:var(--muted)">
    <span class="status-dot online" id="statusDot"></span>
    <span id="statusText">已连接</span>
  </div>
</header>
<main>
  <div class="panel">
    <div class="panel-header">项目管理</div>
    <div class="panel-body" style="display:flex;flex-direction:column;gap:8px">
      <div class="form-group">
        <label>Prompt</label>
        <textarea id="promptInput" placeholder="描述你想要的算法可视化，例如：展示 Dijkstra 算法在5个节点上的运行过程"></textarea>
      </div>
      <button class="btn btn-primary" onclick="createProject()">创建项目</button>
      <div style="margin-top:12px" id="projectList"></div>
    </div>
  </div>
  <div class="panel" style="grid-row:span 2">
    <div class="panel-header">
      <span>详情 / 日志</span>
      <div style="flex:1"></div>
      <div class="tabs" style="border:none;margin:0;padding:0">
        <button class="tab active" onclick="switchTab(event,'log')">实时日志</button>
        <button class="tab" onclick="switchTab(event,'detail')">项目详情</button>
        <button class="tab" onclick="switchTab(event,'conv')">对话记录</button>
        <button class="tab" onclick="switchTab(event,'versions')">版本管理</button>
      </div>
    </div>
    <div class="panel-body">
      <div class="tab-content active" id="tab-log">
        <div id="logContainer" class="empty-state" style="text-align:left;padding:0">
          选择左侧项目查看实时日志
        </div>
      </div>
      <div class="tab-content" id="tab-detail">
        <div id="detailContainer" class="empty-state">选择项目查看详情</div>
      </div>
      <div class="tab-content" id="tab-conv">
        <div id="convContainer" class="empty-state">选择项目查看对话记录</div>
      </div>
      <div class="tab-content" id="tab-versions">
        <div id="versionContainer" class="empty-state">选择项目查看版本信息</div>
      </div>
    </div>
  </div>
</main>
<script>
const API='';
let activeProject=null,eventSource=null;

async function api(path,opts={}){
  const r=await fetch(API+path,{headers:{'Content-Type':'application/json'},...opts});
  if(!r.ok){const e=await r.text();throw new Error(e||r.statusText)}
  return r.json();
}

async function loadProjects(){
  const data=await api('/api/projects');
  const el=document.getElementById('projectList');
  if(!data.projects||data.projects.length===0){
    el.innerHTML='<div class="empty-state">暂无项目</div>';
    return;
  }
  el.innerHTML=data.projects.map(p=>'<div class="card" onclick="selectProject(\''+p.project_id+'\')" id="card-'+p.project_id+'">'+
    '<div class="card-title">'+esc(p.title)+' <span class="badge badge-'+statusClass(p.status)+'">'+statusText(p.status)+'</span></div>'+
    '<div class="card-meta"><span>'+new Date(p.created_at*1000).toLocaleString()+'</span>'+(p.algorithm_type?'<span>'+esc(p.algorithm_type)+'</span>':'')+'</div>'+
    '</div>').join('');
}

function selectProject(id){
  activeProject=id;
  document.querySelectorAll('.card').forEach(c=>c.style.borderColor='');
  const card=document.getElementById('card-'+id);
  if(card)card.style.borderColor='var(--accent)';
  connectSSE(id);
  loadProjectDetail(id);
  loadConversation(id);
  loadVersions(id);
}

async function createProject(){
  const prompt=document.getElementById('promptInput').value.trim();
  if(!prompt)return;
  try{
    const r=await api('/api/project/create',{method:'POST',body:JSON.stringify({prompt})});
    await loadProjects();
    selectProject(r.project_id);
    document.getElementById('promptInput').value='';
  }catch(e){alert('创建失败: '+e.message)}
}

function connectSSE(id){
  if(eventSource){eventSource.close();eventSource=null}
  const el=document.getElementById('logContainer');
  el.innerHTML='<div style="font-size:12px;color:var(--muted);margin-bottom:8px">已连接到项目 '+id.substring(0,8)+'...</div><div id="logLines"></div>';
  eventSource=new EventSource(API+'/api/project/'+id+'/stream');
  eventSource.addEventListener('agent_progress',e=>{appendLog(JSON.parse(e.data).delta_text,'agt-obs')});
  eventSource.addEventListener('init',e=>{appendLog(formatSSE(JSON.parse(e.data)),'stage-init')});
  eventSource.addEventListener('understand',e=>{appendLog(formatSSE(JSON.parse(e.data)),'stage-init')});
  eventSource.addEventListener('define',e=>{appendLog(formatSSE(JSON.parse(e.data)),'stage-define')});
  eventSource.addEventListener('layout',e=>{appendLog(formatSSE(JSON.parse(e.data)),'stage-layout')});
  eventSource.addEventListener('code',e=>{appendLog(formatSSE(JSON.parse(e.data)),'stage-code')});
  eventSource.addEventListener('check',e=>{appendLog(formatSSE(JSON.parse(e.data)),'stage-check')});
  eventSource.addEventListener('done',e=>{appendLog('项目完成!','stage-done');eventSource.close();loadProjects();loadProjectDetail(id)});
  eventSource.onerror=()=>{appendLog('[SSE 连接断开]','stage-done')};
}

function formatSSE(d){return d.agent_step?(d.agent_step.agent_name+': '+(d.agent_step.summary||'')):d.type}

function appendLog(msg,cls){
  const el=document.getElementById('logLines');
  if(!el)return;
  const ts=new Date().toLocaleTimeString();
  el.innerHTML+='<div class="log-line"><span class="ts">'+ts+'</span><span class="'+cls+'">'+esc(msg)+'</span></div>';
  el.parentElement.scrollTop=el.parentElement.scrollHeight;
}

async function loadProjectDetail(id){
  try{
    const d=await api('/api/project/'+id);
    const el=document.getElementById('detailContainer');
    el.innerHTML='<div class="detail-section"><h3>基本信息</h3>'+
      '<div class="two-col"><div><label>项目ID</label><p style="font-size:12px;word-break:break-all">'+esc(d.project_id)+'</p></div>'+
      '<div><label>标题</label><p>'+esc(d.title)+'</p></div>'+
      '<div><label>状态</label><p><span class="badge badge-'+statusClass(d.status)+'">'+statusText(d.status)+'</span></p></div>'+
      '<div><label>创建时间</label><p style="font-size:12px">'+new Date(d.created_at*1000).toLocaleString()+'</p></div>'+
      (d.completed_at?'<div><label>完成时间</label><p style="font-size:12px">'+new Date(d.completed_at*1000).toLocaleString()+'</p></div>':'')+
      '</div></div>'+
      '<div class="detail-section"><h3>Prompt</h3><p style="font-size:13px">'+esc(d.prompt)+'</p></div>'+
      (d.slots?'<div class="detail-section"><h3>槽位</h3>'+Object.entries(d.slots).filter(([k,v])=>v!==null).map(([k,v])=>'<div class="slot-item"><span class="slot-name">'+k+'</span><span>'+esc(String(v))+'</span></div>').join('')+'</div>':'')+
      (d.error_message?'<div class="detail-section"><h3 style="color:var(--red)">错误</h3><p style="font-size:13px;color:var(--red)">'+esc(d.error_message)+'</p></div>':'');
  }catch(e){document.getElementById('detailContainer').innerHTML='<div class="empty-state">加载失败: '+esc(e.message)+'</div>'}
}

async function loadConversation(id){
  try{
    const d=await api('/api/project/'+id+'/conversation');
    const el=document.getElementById('convContainer');
    if(!d.messages||d.messages.length===0){el.innerHTML='<div class="empty-state">暂无对话记录</div>';return}
    el.innerHTML=d.messages.map(m=>'<div class="conv-msg '+m.role+'"><div class="conv-role">'+m.role.toUpperCase()+' <span class="conv-time">'+new Date(m.timestamp*1000).toLocaleString()+'</span></div><div>'+esc(m.content)+'</div></div>').join('');
  }catch(e){document.getElementById('convContainer').innerHTML='<div class="empty-state">加载失败</div>'}
}

async function loadVersions(id){
  try{
    const d=await api('/api/project/'+id+'/versions');
    const el=document.getElementById('versionContainer');
    if(!d.versions||d.versions.length===0){el.innerHTML='<div class="empty-state">暂无版本</div>';return}
    el.innerHTML='<p style="font-size:12px;color:var(--muted);margin-bottom:8px">当前版本: <strong>'+esc(d.current_version)+'</strong></p>'+
      d.versions.map(v=>'<div class="card" style="cursor:default">'+
      '<div class="card-title">'+esc(v.version_tag)+' <span class="badge badge-'+verStatusClass(v.status)+'">'+verStatusText(v.status)+'</span></div>'+
      '<div class="card-meta"><span>'+new Date(v.created_at*1000).toLocaleString()+'</span>'+
      (v.code_length?'<span>'+v.code_length+' 字符</span>':'')+
      (v.token_usage?'<span>'+v.token_usage+' tokens</span>':'')+'</div>'+
      '<button class="btn btn-sm btn-ghost" onclick="viewCode(\''+activeProject+'\',\''+v.version_id+'\')">查看代码</button>'+
      '</div>').join('');
  }catch(e){document.getElementById('versionContainer').innerHTML='<div class="empty-state">加载失败</div>'}
}

async function viewCode(pid,vid){
  try{
    const d=await api('/api/project/'+pid+'/versions/'+vid);
    const el=document.getElementById('versionContainer');
    el.innerHTML+='<code-block style="background:#12141c;border:1px solid var(--border);margin-top:12px">'+esc(d.code_content)+'</code-block>';
    el.scrollTop=el.scrollHeight;
  }catch(e){}
}

function switchTab(e,name){
  document.querySelectorAll('.tab').forEach(t=>t.classList.remove('active'));
  document.querySelectorAll('.tab-content').forEach(c=>c.classList.remove('active'));
  e.target.classList.add('active');
  document.getElementById('tab-'+name).classList.add('active');
}

function statusText(s){return{0:'等待中',1:'运行中',2:'已完成',3:'失败',4:'已取消'}[s]||'未知'}
function statusClass(s){return{0:'pending',1:'running',2:'succeeded',3:'failed',4:'cancelled'}[s]||''}
function verStatusText(s){return{0:'等待中',1:'成功',2:'失败',3:'已回退'}[s]||'未知'}
function verStatusClass(s){return{0:'pending',1:'succeeded',2:'failed',3:'succeeded'}[s]||''}
function esc(s){if(!s)return'';const d=document.createElement('div');d.textContent=s;return d.innerHTML}

async function checkHealth(){
  try{await fetch(API+'/health');document.getElementById('statusDot').className='status-dot online';document.getElementById('statusText').textContent='已连接'}
  catch(e){document.getElementById('statusDot').className='status-dot offline';document.getElementById('statusText').textContent='断开连接'}
}

loadProjects();checkHealth();
setInterval(checkHealth,5000);
setInterval(()=>{if(activeProject)loadProjects()},3000);
</script>
</body>
</html>`

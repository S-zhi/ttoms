package main

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0">
<title>BToms - AI 算法可视化</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
<style>
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
:root{
  --bg:#000;--s1:#08080a;--s2:#0d0d10;--s3:#141418;--b1:#1c1c22;--b2:#27272e;
  --t1:#fafafa;--t2:#a1a1aa;--t3:#52525b;
  --a1:#6366f1;--a2:#818cf8;--ag:rgba(99,102,241,.12);
  --g1:#22c55e;--g2:rgba(34,197,94,.12);--r1:#ef4444;--r2:rgba(239,68,68,.12);
  --y1:#f59e0b;--y2:rgba(245,158,11,.12);
  --r:8px;--r2:6px;--r3:10px;
}
html,body{height:100%}
body{font-family:'Inter',-apple-system,BlinkMacSystemFont,system-ui,sans-serif;background:var(--bg);color:var(--t1);font-size:13px;line-height:1.5;-webkit-font-smoothing:antialiased}
::-webkit-scrollbar{width:0}

.auth-page{display:flex;align-items:center;justify-content:center;min-height:100vh;padding:24px;background:var(--bg)}
.auth-page::before{content:'';position:fixed;inset:0;background:radial-gradient(ellipse at 30% 20%,rgba(99,102,241,.06) 0%,transparent 50%),radial-gradient(ellipse at 70% 80%,rgba(99,102,241,.04) 0%,transparent 50%);pointer-events:none}
.auth-card{width:440px;background:var(--s1);border:1px solid var(--b1);border-radius:16px;padding:40px;box-shadow:0 0 0 1px rgba(255,255,255,.03),0 1px 2px rgba(0,0,0,.3),0 8px 32px rgba(0,0,0,.4);animation:fadeIn .6s ease}
@keyframes fadeIn{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:translateY(0)}}
.auth-icon{width:40px;height:40px;border-radius:10px;background:linear-gradient(135deg,var(--a1),var(--a2));display:flex;align-items:center;justify-content:center;font-size:18px;font-weight:700;color:#fff;margin-bottom:24px}
.auth-card h1{font-size:20px;font-weight:700;letter-spacing:-.3px;margin-bottom:4px}
.auth-card .sub{font-size:13px;color:var(--t2);margin-bottom:28px}
.auth-field{margin-bottom:18px}
.auth-field label{display:block;font-size:12px;font-weight:500;color:var(--t2);margin-bottom:6px}
.auth-field input{width:100%;height:42px;padding:0 12px;background:var(--s2);border:1px solid var(--b1);border-radius:var(--r2);color:var(--t1);font:inherit;font-size:13px;outline:none;transition:border-color .15s,box-shadow .15s}
.auth-field input:focus{border-color:var(--a1);box-shadow:0 0 0 3px var(--ag)}
.auth-field input::placeholder{color:var(--t3)}
.auth-btn{width:100%;height:42px;background:var(--a1);color:#fff;border:none;border-radius:var(--r2);font:inherit;font-size:13px;font-weight:600;cursor:pointer;transition:background .15s}
.auth-btn:hover{background:var(--a2)}
.auth-btn:disabled{opacity:.5;cursor:not-allowed}
.auth-msg{font-size:12px;padding:10px 12px;border-radius:var(--r2);margin-top:16px;display:none}
.auth-msg.err{display:block;background:var(--r2);color:var(--r1)}
.auth-msg.ok{display:block;background:var(--g2);color:var(--g1)}
.auth-switch{margin-top:20px;text-align:center;font-size:13px;color:var(--t2)}
.auth-switch a{color:var(--a2);cursor:pointer;font-weight:500;margin-left:4px}
.auth-switch a:hover{text-decoration:underline}

.app{display:none;height:100%;flex-direction:column;background:var(--bg)}
.app.show{display:flex}
.nav{display:flex;align-items:center;height:48px;padding:0 16px;border-bottom:1px solid var(--b1);background:rgba(8,8,10,.8);backdrop-filter:blur(12px);flex-shrink:0;gap:12px}
.nav-logo{width:28px;height:28px;border-radius:7px;background:linear-gradient(135deg,var(--a1),var(--a2));color:#fff;display:flex;align-items:center;justify-content:center;font-size:13px;font-weight:700}
.nav-title{font-size:13px;font-weight:600;letter-spacing:-.2px}
.nav-meta{font-size:11px;color:var(--t3);margin-left:6px}
.nav-spacer{flex:1}
.nav-btn{height:30px;padding:0 12px;font-size:12px;font-weight:500;color:var(--t2);background:transparent;border:1px solid var(--b1);border-radius:var(--r2);cursor:pointer;font-family:inherit;transition:all .15s}
.nav-btn:hover{color:var(--t1);border-color:var(--b2);background:var(--s2)}

.main-grid{flex:1;display:grid;grid-template-columns:280px 1fr 1fr;overflow:hidden}
.panel{display:flex;flex-direction:column;border-right:1px solid var(--b1);overflow:hidden;background:var(--s1)}
.panel:last-child{border-right:none}
.panel-hd{display:flex;align-items:center;height:40px;padding:0 16px;border-bottom:1px solid var(--b1);flex-shrink:0;gap:8px}
.panel-hd span{font-size:11px;font-weight:600;color:var(--t3);text-transform:uppercase;letter-spacing:.5px}
.panel-bd{flex:1;overflow-y:auto;padding:12px}

.panel-mid{display:flex;flex-direction:column;border-right:1px solid var(--b1);overflow:hidden;background:var(--bg)}
.mid-tabs{display:flex;height:40px;border-bottom:1px solid var(--b1);flex-shrink:0;padding:0 12px;gap:0;background:var(--s1)}
.mid-tab{height:40px;padding:0 16px;font-size:12px;font-weight:500;color:var(--t3);background:none;border:none;border-bottom:2px solid transparent;cursor:pointer;font-family:inherit;transition:all .15s;white-space:nowrap}
.mid-tab:hover{color:var(--t2)}
.mid-tab.sel{color:var(--t1);border-bottom-color:var(--a1)}
.mid-body{flex:1;overflow-y:auto;padding:16px}

.input-wrap{padding:12px;border-bottom:1px solid var(--b1)}
.input-wrap textarea{width:100%;height:64px;resize:none;background:transparent;border:1px solid var(--b1);border-radius:var(--r2);color:var(--t1);padding:8px 10px;font:inherit;font-size:12px;outline:none;transition:border-color .15s}
.input-wrap textarea:focus{border-color:var(--a1)}
.input-wrap textarea::placeholder{color:var(--t3)}
.input-wrap .btn-wrap{margin-top:8px;display:flex;gap:8px}

.btn{display:inline-flex;align-items:center;justify-content:center;gap:6px;height:32px;padding:0 14px;border-radius:var(--r2);font-size:12px;font-weight:600;cursor:pointer;border:none;font-family:inherit;transition:all .15s;white-space:nowrap}
.btn:active{transform:scale(.98)}
.btn-p{background:var(--a1);color:#fff}
.btn-p:hover{background:var(--a2)}
.btn-p:disabled{opacity:.4;pointer-events:none}
.btn-s{background:var(--s2);color:var(--t2);border:1px solid var(--b1)}
.btn-s:hover{background:var(--s3);color:var(--t1)}
.btn-xs{height:26px;padding:0 8px;font-size:11px;font-weight:500}

.project-card{padding:10px 12px;border-radius:var(--r2);cursor:pointer;margin-bottom:4px;transition:background .1s;border:1px solid transparent}
.project-card:hover{background:var(--s2);border-color:var(--b1)}
.project-card.sel{background:var(--ag);border-color:rgba(99,102,241,.2)}
.project-card .pc-title{font-size:12px;font-weight:500;margin-bottom:2px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.project-card .pc-meta{font-size:10px;color:var(--t3);display:flex;align-items:center;gap:8px}
.pill{display:inline-flex;align-items:center;gap:4px;padding:1px 8px;border-radius:10px;font-size:10px;font-weight:600;white-space:nowrap}
.pill-run{background:var(--ag);color:var(--a2)}.pill-ok{background:var(--g2);color:var(--g1)}
.pill-fail{background:var(--r2);color:var(--r1)}.pill-pend{background:var(--y2);color:var(--y1)}
.pulse-dot{width:5px;height:5px;border-radius:50%;display:inline-block}
.pill-run .pulse-dot{background:var(--a2);animation:pulse 1.5s infinite}
@keyframes pulse{0%,100%{opacity:1}50%{opacity:.3}}

.log-line{display:flex;gap:8px;padding:4px 0;font-size:11px;line-height:1.6;border-bottom:1px solid rgba(28,28,34,.5)}
.log-time{color:var(--t3);flex-shrink:0;font-size:10px;font-family:'SF Mono','JetBrains Mono',monospace;min-width:56px;padding-top:1px}
.lc-in{color:#a5b4fc}.lc-df{color:#c4b5fd}.lc-lo{color:#6ee7b7}.lc-cd{color:#fcd34d}.lc-ck{color:#f0abfc}.lc-dn{color:var(--g1)}.lc-ag{color:var(--t3)}

.detail-grid{display:grid;grid-template-columns:1fr 1fr;gap:10px;margin-bottom:16px}
.dg-item{padding:12px;border-radius:var(--r2);border:1px solid var(--b1);background:var(--s1)}
.dg-item .dg-label{font-size:10px;font-weight:600;color:var(--t3);text-transform:uppercase;letter-spacing:.4px;margin-bottom:4px}
.dg-item .dg-val{font-size:13px;font-weight:500}
.dg-item .dg-val-sm{font-size:11px;color:var(--t2);font-family:'SF Mono','JetBrains Mono',monospace}
.section-label{font-size:10px;font-weight:700;color:var(--t3);text-transform:uppercase;letter-spacing:.5px;margin:20px 0 8px;padding-bottom:6px;border-bottom:1px solid var(--b1)}
.content-block{font-size:12px;line-height:1.7;padding:12px;background:var(--s1);border:1px solid var(--b1);border-radius:var(--r2);color:var(--t2)}
.content-block.danger{background:var(--r2);border-color:rgba(239,68,68,.15);color:var(--r1)}
.code-block{font-family:'SF Mono','JetBrains Mono',monospace;font-size:11px;line-height:1.65;white-space:pre-wrap;word-break:break-all;color:#a5b4fc;padding:0}
.conv-msg{margin-bottom:10px;padding:12px;border-radius:var(--r2);border:1px solid var(--b1);background:var(--s1);font-size:12px;line-height:1.6}
.conv-msg.user{border-left:2px solid var(--a1)}
.conv-msg.asst{border-left:2px solid var(--g1)}
.conv-role{font-size:10px;font-weight:700;text-transform:uppercase;letter-spacing:.3px;color:var(--t3);margin-bottom:4px;display:flex;align-items:center;gap:8px}
.conv-time{font-weight:400;font-size:10px;color:var(--t3)}

.preview-wrap{height:100%;display:flex;align-items:center;justify-content:center;background:#fff}
.preview-wrap iframe{width:100%;height:100%;border:none}
.right-tabs{display:flex;height:40px;border-bottom:1px solid var(--b1);flex-shrink:0;padding:0 12px;gap:0;background:var(--s1)}
.rtab{height:40px;padding:0 16px;font-size:12px;font-weight:500;color:var(--t3);background:none;border:none;border-bottom:2px solid transparent;cursor:pointer;font-family:inherit;transition:all .15s;white-space:nowrap;display:flex;align-items:center;gap:6px}
.rtab:hover{color:var(--t2)}
.rtab.sel{color:var(--t1);border-bottom-color:var(--a1)}
.rtab .r-dot{width:5px;height:5px;border-radius:50%;background:var(--g1);display:none}
.rtab .r-dot.show{display:block;animation:pulse 2s infinite}
.right-body{flex:1;overflow-y:auto}

.empty-state{display:flex;flex-direction:column;align-items:center;justify-content:center;padding:60px 20px;color:var(--t3);text-align:center;height:100%}
.empty-state .es-icon{font-size:28px;margin-bottom:12px;opacity:.4}
.empty-state h3{font-size:13px;font-weight:500;color:var(--t2);margin-bottom:4px}
.empty-state p{font-size:12px;color:var(--t3);max-width:220px}

.toast{position:fixed;bottom:20px;right:20px;padding:10px 16px;border-radius:var(--r2);font-size:12px;font-weight:500;z-index:100;display:none;animation:toastIn .3s;box-shadow:0 4px 16px rgba(0,0,0,.6)}
.toast.err{display:block;background:#3b1219;border:1px solid rgba(239,68,68,.2);color:var(--r1)}
@keyframes toastIn{from{transform:translateY(8px);opacity:0}to{transform:translateY(0);opacity:1}}
</style>
</head>
<body>
<div id="authPage" class="auth-page">
<div class="auth-card">
  <div class="auth-icon">BT</div>
  <h1 id="formTitle">Welcome back</h1>
  <p class="sub" id="formSubtitle">Log in to your BToms workspace.</p>
  <form id="authForm" onsubmit="return false">
    <div class="auth-field" id="nameField" style="display:none">
      <label>Name</label><input id="displayName" type="text" placeholder="Your name" autocomplete="name">
    </div>
    <div class="auth-field">
      <label>Email</label><input id="email" type="email" placeholder="name@example.com" autocomplete="email" required>
    </div>
    <div class="auth-field">
      <label>Password</label><input id="password" type="password" placeholder="Enter password" autocomplete="current-password" minlength="6" required>
    </div>
    <div class="auth-field" id="confirmField" style="display:none">
      <label>Confirm password</label><input id="confirmPw" type="password" placeholder="Re-enter password" minlength="6">
    </div>
    <div class="auth-field" id="inviteField" style="display:none">
      <label>Invite code</label><input id="inviteCode" type="text" placeholder="Enter invite code" required>
    </div>
    <button class="auth-btn" type="submit" id="submitBtn">Sign in</button>
    <p class="auth-msg" id="authMsg"></p>
  </form>
  <div class="auth-switch">
    <span id="footerPrompt">Don't have an account?</span><a id="footerAction" onclick="toggleMode()">Sign up</a>
  </div>
</div>
</div>

<div class="app" id="mainApp">
<nav class="nav">
  <div class="nav-logo">BT</div>
  <span class="nav-title">BToms</span>
  <span class="nav-meta" id="userInfo"></span>
  <span class="nav-spacer"></span>
  <button class="nav-btn" onclick="logout()">Log out</button>
</nav>
<div class="main-grid">
<div class="panel">
  <div class="input-wrap">
    <textarea id="pi" placeholder="Describe your algorithm...&#10;e.g. Dijkstra shortest path on 7-node graph" onkeydown="if(event.key==='Enter'&&!event.shiftKey){event.preventDefault();create()}"></textarea>
    <div class="btn-wrap"><button class="btn btn-p" onclick="create()" style="flex:1">Create project</button></div>
  </div>
  <div class="panel-bd" id="plist"><div class="empty-state"><div class="es-icon">+</div><h3>No projects yet</h3><p>Describe an algorithm above to generate a visualization.</p></div></div>
</div>
<div class="panel-mid">
  <div class="mid-tabs">
    <button class="mid-tab sel" data-mtab="log">Log</button>
    <button class="mid-tab" data-mtab="detail">Details</button>
    <button class="mid-tab" data-mtab="conv">Conversation</button>
  </div>
  <div class="mid-body" id="pn-log"><div class="empty-state"><div class="es-icon">+</div><h3>Select a project</h3><p>Click a project to view live generation logs.</p></div></div>
  <div class="mid-body" id="pn-detail" style="display:none"><div class="empty-state"><div class="es-icon">+</div><h3>Project details</h3><p>Select a project to view its details.</p></div></div>
  <div class="mid-body" id="pn-conv" style="display:none"><div class="empty-state"><div class="es-icon">+</div><h3>Conversation</h3><p>View the AI reasoning process.</p></div></div>
</div>
<div class="panel">
  <div class="right-tabs">
    <button class="rtab sel" data-rtab="preview">Preview<span class="r-dot" id="previewDot"></span></button>
    <button class="rtab" data-rtab="code">Code<span class="r-dot" id="codeDot"></span></button>
  </div>
  <div class="right-body" id="pn-preview"><div class="empty-state"><div class="es-icon">+</div><h3>Waiting for generation</h3><p>The visualization will appear here once complete.</p></div></div>
  <div class="right-body" id="pn-code" style="display:none"><div class="empty-state"><div class="es-icon">+</div><h3>Source code</h3><p>The generated HTML will appear here once complete.</p></div></div>
</div>
</div>
</div>
<div class="toast err" id="toast"></div>

<script>
var token='',isRegister=false,cur=null,es=null;

function T(m){var e=document.getElementById('toast');e.textContent=m;e.style.display='block';setTimeout(function(){e.style.display='none'},4000)}
function setMsg(m,c){var e=document.getElementById('authMsg');e.textContent=m;e.className='auth-msg '+(c||'');e.style.display=m?'block':'none'}

function toggleMode(){
  isRegister=!isRegister;setMsg('','');
  document.getElementById('formTitle').textContent=isRegister?'Create account':'Welcome back';
  document.getElementById('formSubtitle').textContent=isRegister?'Sign up for a BToms workspace.':'Log in to your BToms workspace.';
  document.getElementById('submitBtn').textContent=isRegister?'Create account':'Sign in';
  ['nameField','confirmField','inviteField'].forEach(function(id){document.getElementById(id).style.display=isRegister?'block':'none'});
  document.getElementById('footerPrompt').textContent=isRegister?'Already have an account?':"Don't have an account?";
  document.getElementById('footerAction').textContent=isRegister?'Sign in':'Sign up';
  document.getElementById('password').autocomplete=isRegister?'new-password':'current-password'
}

async function doAuth(){
  setMsg('','');
  var email=document.getElementById('email').value.trim(),pw=document.getElementById('password').value,name=document.getElementById('displayName').value.trim();
  if(!email||!pw){setMsg('Please fill in all fields.','err');return}
  if(pw.length<6){setMsg('Password must be at least 6 characters.','err');return}
  var body={email:email,password:pw},url=isRegister?'/api/auth/register':'/api/auth/login';
  if(isRegister){
    if(!name)name=email.split('@')[0];
    if(pw!==document.getElementById('confirmPw').value){setMsg('Passwords do not match.','err');return}
    var invite=document.getElementById('inviteCode').value.trim();
    if(!invite){setMsg('Invite code is required.','err');return}
    body.display_name=name;body.invite_code=invite
  }
  var btn=document.getElementById('submitBtn');btn.disabled=true;btn.textContent='Please wait...';
  try{
    var r=await fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}),d=await r.json();
    if(!r.ok){setMsg(d.message||'Request failed','err');btn.disabled=false;btn.textContent=isRegister?'Create account':'Sign in';return}
    token=d.access_token;localStorage.setItem('btoms_token',token);localStorage.setItem('btoms_user',JSON.stringify({name:d.display_name||email,email:d.email}));
    document.getElementById('authPage').style.display='none';document.getElementById('mainApp').classList.add('show');
    document.getElementById('userInfo').textContent=(d.display_name||email);load()
  }catch(e){setMsg('Network error','err')}
  btn.disabled=false;btn.textContent=isRegister?'Create account':'Sign in'
}
function logout(){token='';es&&es.close();localStorage.removeItem('btoms_token');localStorage.removeItem('btoms_user');document.getElementById('mainApp').classList.remove('show');document.getElementById('authPage').style.display='flex'}
document.getElementById('authForm').addEventListener('submit',function(e){e.preventDefault();doAuth()});

function E(s){if(!s)return'';var d=document.createElement('div');d.textContent=s;return d.innerHTML}
function SS(s){return['Pending','Running','Done','Failed','Cancelled'][s]||'?'}
function SC(s){return['pend','run','ok','fail','cxl'][s]||''}
async function api(p,o){
  if(!o)o={};o.headers=o.headers||{};o.headers['Content-Type']='application/json';
  if(token)o.headers['Authorization']='Bearer '+token;
  var r=await fetch(p,o);if(r.status===401){token='';logout();throw new Error('Session expired')}
  if(!r.ok)throw new Error(await r.text());return r.json()
}

async function load(){
  try{var d=await api('/api/projects'),e=document.getElementById('plist');
  if(!d.projects||!d.projects.length){e.innerHTML='<div class="empty-state"><div class="es-icon">+</div><h3>No projects</h3><p>Describe an algorithm to generate visualization.</p></div>';return}
  e.innerHTML='';d.projects.forEach(function(p){
    var div=document.createElement('div');div.className='project-card'+(cur===p.project_id?' sel':'');
    div.setAttribute('data-pid',p.project_id);div.addEventListener('click',function(){sel(p.project_id)});
    var cls=SC(p.status),dot='';if(p.status===1)dot='<span class="pulse-dot"></span>';
    div.innerHTML='<div class="pc-title">'+E(p.title)+'</div><div class="pc-meta"><span class="pill pill-'+cls+'">'+dot+' '+SS(p.status)+'</span><span>'+new Date(p.created_at*1000).toLocaleDateString()+'</span></div>';
    e.appendChild(div)
  })}catch(ex){T(ex.message)}
}

function sel(id){
  cur=id;document.querySelectorAll('.project-card').forEach(function(c){c.classList.toggle('sel',c.getAttribute('data-pid')===id)});
  connectSSE(id);loadDetail(id);loadConv(id);loadVersionCode(id)
}

async function create(){
  var p=document.getElementById('pi').value.trim();if(!p)return;
  var btn=document.querySelector('.btn-p');btn.disabled=true;btn.textContent='Creating...';
  try{var d=await api('/api/project/create',{method:'POST',body:JSON.stringify({prompt:p})});await load();sel(d.project_id);document.getElementById('pi').value=''}catch(ex){T(ex.message)}
  btn.disabled=false;btn.textContent='Create project'
}

function connectSSE(id){
  if(es){es.close();es=null}
  var e=document.getElementById('pn-log');e.innerHTML='<div style="font-size:11px;color:var(--t3);margin-bottom:10px">Connected to '+id.substring(0,8)+'...</div><div id="logLns"></div>';
  es=new EventSource('/api/project/'+id+'/stream');
  es.addEventListener('agent_progress',function(ev){addLog(JSON.parse(ev.data).delta_text,'ag')});
  [{k:'init',c:'in'},{k:'define',c:'df'},{k:'layout',c:'lo'},{k:'code',c:'cd'},{k:'check',c:'ck'},{k:'done',c:'dn'}].forEach(function(s){
    es.addEventListener(s.k,function(ev){var d=JSON.parse(ev.data);addLog(d.agent_step?d.agent_step.agent_name+': '+(d.agent_step.summary||''):d.type,s.c);if(s.k==='done'){es.close();load();loadDetail(id);loadVersionCode(id)}})
  })
}

function addLog(m,cl){var e=document.getElementById('logLns');if(!e)return;var t=new Date().toLocaleTimeString();e.innerHTML+='<div class="log-line"><span class="log-time">'+t+'</span><span class="lc-'+cl+'">'+E(m)+'</span></div>';e.parentElement.scrollTop=e.parentElement.scrollHeight}

async function loadDetail(id){
  try{var d=await api('/api/project/'+id),h='';
  h+='<div class="detail-grid"><div class="dg-item"><div class="dg-label">ID</div><div class="dg-val-sm">'+E(d.project_id)+'</div></div>';
  h+='<div class="dg-item"><div class="dg-label">Title</div><div class="dg-val">'+E(d.title)+'</div></div>';
  h+='<div class="dg-item"><div class="dg-label">Status</div><span class="pill pill-'+SC(d.status)+'">'+SS(d.status)+'</span></div>';
  h+='<div class="dg-item"><div class="dg-label">Created</div><div class="dg-val-sm">'+new Date(d.created_at*1000).toLocaleString()+'</div></div>';
  if(d.completed_at)h+='<div class="dg-item"><div class="dg-label">Completed</div><div class="dg-val-sm">'+new Date(d.completed_at*1000).toLocaleString()+'</div></div>';
  h+='</div><div class="section-label">Prompt</div><div class="content-block">'+E(d.prompt)+'</div>';
  if(d.slots){var entries=Object.entries(d.slots).filter(function(e){return e[1]!==null});if(entries.length){h+='<div class="section-label">Slots</div><div class="detail-grid">';entries.forEach(function(e){h+='<div class="dg-item"><div class="dg-label">'+e[0]+'</div><div class="dg-val-sm">'+E(String(e[1]))+'</div></div>'});h+='</div>'}}
  if(d.error_message)h+='<div class="section-label">Error</div><div class="content-block danger">'+E(d.error_message)+'</div>';
  if(d.status===2)h+='<div style="margin-top:16px"><button class="btn btn-p btn-xs" onclick="swRight(\'preview\')">View visualization</button></div>';
  document.getElementById('pn-detail').innerHTML=h}catch(ex){}
}

async function loadConv(id){
  try{var d=await api('/api/project/'+id+'/conversation'),e=document.getElementById('pn-conv');
  if(!d.messages||!d.messages.length){e.innerHTML='<div class="empty-state"><div class="es-icon">+</div><h3>No messages</h3></div>';return}
  e.innerHTML=d.messages.map(function(m){return '<div class="conv-msg '+(m.role==='user'?'user':'asst')+'"><div class="conv-role">'+m.role.toUpperCase()+'<span class="conv-time">'+new Date(m.timestamp*1000).toLocaleString()+'</span></div>'+E(m.content)+'</div>'}).join('')}catch(ex){}
}

async function loadVersionCode(id){
  var retries=0,tryLoad=function(){
    api('/api/project/'+id+'/versions').then(function(d){
      if(!d.versions||!d.versions.length){if(retries++<5)setTimeout(tryLoad,1500);return}
      var vid=d.versions[0].version_id;
      api('/api/project/'+id+'/versions/'+vid).then(function(c){
        if(c.code_content&&c.code_content.length>100){
          document.getElementById('pn-code').innerHTML='<div style="padding:12px;display:flex;flex-direction:column;height:100%"><div style="display:flex;align-items:center;gap:8px;margin-bottom:10px"><button class="btn btn-p btn-xs" onclick="showPreview()">Preview</button><span style="flex:1"></span><span style="font-size:10px;color:var(--t3);font-family:monospace">'+E(c.version_tag)+' &middot; '+c.code_content.length.toLocaleString()+' chars</span></div><div class="code-block" style="flex:1;overflow:auto">'+E(c.code_content)+'</div></div>';
          showPreview(c.code_content);
          document.getElementById('previewDot').classList.add('show');document.getElementById('codeDot').classList.add('show');swRight('preview')
        }else{if(retries++<5)setTimeout(tryLoad,1500)}
      }).catch(function(){if(retries++<5)setTimeout(tryLoad,1500)})
    }).catch(function(){if(retries++<5)setTimeout(tryLoad,1500)})
  };tryLoad()
}

function swRight(n){
  document.querySelectorAll('.rtab').forEach(function(x){x.classList.remove('sel')});
  document.querySelectorAll('.right-body').forEach(function(x){x.style.display='none'});
  var tb=document.querySelector('.rtab[data-rtab='+n+']');if(tb)tb.classList.add('sel');
  var pn=document.getElementById('pn-'+n);if(pn)pn.style.display='block'
}

window.showPreview=function(html){
  if(!html){var cb=document.querySelector('.code-block');if(!cb)return;html=cb.textContent}
  var wrap=document.getElementById('pn-preview');if(!wrap)return;
  wrap.innerHTML='<div class="preview-wrap"><iframe sandbox="allow-scripts" src="data:text/html;charset=utf-8,'+encodeURIComponent(html)+'"></iframe></div>'
};

document.querySelectorAll('.mid-tab').forEach(function(b){b.addEventListener('click',function(){
  var n=this.getAttribute('data-mtab');document.querySelectorAll('.mid-tab').forEach(function(x){x.classList.remove('sel')});
  document.querySelectorAll('[id^="pn-"]').forEach(function(x){if(x.id.indexOf('pn-log')===0||x.id.indexOf('pn-detail')===0||x.id.indexOf('pn-conv')===0)x.style.display='none'});
  this.classList.add('sel');var pn=document.getElementById('pn-'+n);if(pn)pn.style.display='block'
})});
document.querySelectorAll('.rtab').forEach(function(b){b.addEventListener('click',function(){swRight(b.getAttribute('data-rtab'))})});

(function(){var s=localStorage.getItem('btoms_token');if(s){token=s;document.getElementById('authPage').style.display='none';document.getElementById('mainApp').classList.add('show');var u=JSON.parse(localStorage.getItem('btoms_user')||'{}');document.getElementById('userInfo').textContent=u.name||u.email||'';load()}setInterval(function(){if(cur)load()},4000)})();
</script>
</body>
</html>`

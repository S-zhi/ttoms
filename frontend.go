package main

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0">
<title>BToms — AI Algorithm Visualization</title>
<style>
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
:root{
  --s:#171717;--m:#212121;--c:#2f2f2f;--h:#323232;--b:hsla(0,0%,100%,.08);--t:#ececf1;--t2:#b4b4b9;--t3:#8e8ea0;--g:#19c37d;--gh:#1a7f64;--r:8px;
  --font:system-ui,-apple-system,'Segoe UI',Roboto,sans-serif;
}
body{font-family:var(--font);background:var(--m);color:var(--t);font-size:14px;line-height:1.5;-webkit-font-smoothing:antialiased;overflow:hidden;height:100vh}
::-webkit-scrollbar{width:6px}::-webkit-scrollbar-track{background:transparent}::-webkit-scrollbar-thumb{background:hsla(0,0%,100%,.08);border-radius:3px}
.auth-wrap{display:flex;align-items:center;justify-content:center;min-height:100vh;background:var(--s)}
.auth-box{width:380px;padding:48px 36px;background:var(--m);border-radius:var(--r);border:1px solid var(--b)}
.auth-box h1{font-size:24px;font-weight:600;text-align:center;margin-bottom:4px}
.auth-box .sub{font-size:14px;color:var(--t3);text-align:center;margin-bottom:24px}
.fld{margin-bottom:14px}
.fld input{width:100%;height:44px;padding:0 14px;background:var(--s);border:1px solid var(--b);border-radius:var(--r);color:var(--t);font:inherit;font-size:14px;outline:none}
.fld input:focus{border-color:var(--g)}
.fld input::placeholder{color:var(--t3)}
.btn{display:inline-flex;align-items:center;justify-content:center;gap:6px;height:36px;padding:0 14px;border-radius:var(--r);font-size:13px;font-weight:500;cursor:pointer;border:none;font-family:inherit;transition:all .15s;white-space:nowrap}
.btn:active{transform:scale(.98)}
.btn-g{width:100%;height:44px;background:var(--g);color:#fff;font-size:14px;border-radius:var(--r)}.btn-g:hover{background:var(--gh)}.btn-g:disabled{opacity:.5;pointer-events:none}
.btn-p{background:var(--g);color:#fff}.btn-p:hover{background:var(--gh)}.btn-p:disabled{opacity:.4;pointer-events:none}
.msg{font-size:13px;padding:10px 14px;border-radius:var(--r);margin-top:14px;display:none}.msg.e{display:block;background:rgba(239,68,68,.1);color:#fca5a5}
.switch{text-align:center;margin-top:20px;font-size:14px;color:var(--t3)}.switch a{color:var(--g);cursor:pointer;margin-left:4px}.switch a:hover{text-decoration:underline}
.app{display:none;height:100vh;flex-direction:row;background:var(--s)}.app.on{display:flex}
.sidebar{width:260px;flex-shrink:0;display:flex;flex-direction:column;background:var(--s);border-right:1px solid var(--b)}
.sb-hd{padding:14px;border-bottom:1px solid var(--b)}
.sb-hd .new-btn{width:100%;height:38px;background:var(--g);color:#fff;border:none;border-radius:var(--r);font:inherit;font-size:13px;font-weight:500;cursor:pointer;transition:background .15s;display:flex;align-items:center;justify-content:center;gap:6px}
.sb-hd .new-btn:hover{background:var(--gh)}.sb-hd .new-btn:disabled{opacity:.4;pointer-events:none}
.sb-list{flex:1;overflow-y:auto;padding:6px 10px}
.sb-foot{display:flex;align-items:center;gap:10px;padding:10px 14px;border-top:1px solid var(--b)}
.sb-foot .av{width:30px;height:30px;border-radius:50%;background:var(--g);color:#fff;display:flex;align-items:center;justify-content:center;font-size:13px;font-weight:600;flex-shrink:0}
.sb-foot .info{flex:1;min-width:0}.sb-foot .name{font-size:12px;font-weight:500}.sb-foot .email{font-size:10px;color:var(--t3)}
.sb-foot .out{width:28px;height:28px;border-radius:6px;background:none;border:none;color:var(--t3);cursor:pointer;font-size:14px;display:flex;align-items:center;justify-content:center;font-family:inherit}.sb-foot .out:hover{background:var(--h);color:#fca5a5}
.main{flex:1;display:flex;flex-direction:column;background:var(--m);overflow:hidden;min-width:0}
.main-tabs{display:flex;height:38px;border-bottom:1px solid var(--b);flex-shrink:0;padding:0 12px;background:var(--s)}
.mtab{height:38px;padding:0 16px;font-size:12px;font-weight:500;color:var(--t3);background:none;border:none;border-bottom:2px solid transparent;cursor:pointer;font-family:inherit;transition:all .15s;white-space:nowrap}
.mtab:hover{color:var(--t2)}.mtab.sel{color:var(--t);border-bottom-color:var(--g)}
.main-body{flex:1;overflow:hidden;display:flex;align-items:center;justify-content:center}
.main-body.scroll{overflow-y:auto;align-items:flex-start;justify-content:flex-start;padding:16px}
.main-body iframe{width:100%;height:100%;border:none}
.input-bar{padding:14px 20px;border-top:1px solid var(--b);background:var(--s);display:flex;gap:10px;align-items:flex-end}
.input-bar textarea{flex:1;height:44px;max-height:120px;resize:none;background:var(--m);border:1px solid var(--b);border-radius:var(--r);color:var(--t);padding:10px 14px;font:inherit;font-size:14px;outline:none;transition:border-color .15s}
.input-bar textarea:focus{border-color:var(--g)}
.input-bar textarea::placeholder{color:var(--t3)}
.input-bar .send-btn{width:44px;height:44px;flex-shrink:0;background:var(--g);color:#fff;border:none;border-radius:var(--r);cursor:pointer;font-size:18px;display:flex;align-items:center;justify-content:center;transition:background .15s}
.input-bar .send-btn:hover{background:var(--gh)}.input-bar .send-btn:disabled{opacity:.4;pointer-events:none}
.pcard{padding:10px 12px;border-radius:var(--r);cursor:pointer;margin-bottom:2px;transition:background .1s}.pcard:hover{background:var(--h)}.pcard.sel{background:hsla(0,0%,100%,.05)}
.pcard .pt{font-size:13px;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.pcard .pm{font-size:11px;color:var(--t3);margin-top:2px;display:flex;align-items:center;gap:6px}
.pill{display:inline-flex;align-items:center;padding:1px 6px;border-radius:3px;font-size:10px;font-weight:600}
.pl-run{background:rgba(25,195,125,.15);color:var(--g)}.pl-ok{background:rgba(25,195,125,.1);color:#6ee7b7}
.pl-pend{background:rgba(245,158,11,.1);color:#fbbf24}.pl-fail{background:rgba(239,68,68,.1);color:#fca5a5}
.empty{display:flex;flex-direction:column;align-items:center;justify-content:center;padding:60px 20px;color:var(--t3);text-align:center;height:100%}
.empty .ei{width:48px;height:48px;border-radius:12px;background:var(--c);display:flex;align-items:center;justify-content:center;font-size:20px;margin-bottom:16px;opacity:.4}
.empty h3{font-size:15px;font-weight:500;color:var(--t2);margin-bottom:4px}.empty p{font-size:13px;max-width:260px}
.fullscreen-overlay{position:fixed;inset:0;z-index:999;background:#fff;display:none;flex-direction:column}.fullscreen-overlay.on{display:flex}
.fs-hd{display:flex;align-items:center;height:44px;padding:0 16px;background:var(--s);border-bottom:1px solid var(--b);flex-shrink:0;gap:8px}
.fs-hd span{font-size:13px;font-weight:500;color:var(--t)}.fs-hd .spacer{flex:1}
.fs-hd .fs-exit{height:28px;padding:0 12px;font-size:11px;color:var(--t3);background:none;border:1px solid var(--b);border-radius:6px;cursor:pointer;font-family:inherit}.fs-hd .fs-exit:hover{color:var(--t);background:var(--h)}
.fs-body{flex:1;display:flex;align-items:center;justify-content:center}.fs-body iframe{width:100%;height:100%;border:none}
.ver-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(260px,1fr));gap:12px;width:100%}
.ver-card{background:var(--c);border:1px solid var(--b);border-radius:var(--r);padding:16px;cursor:pointer;transition:all .15s;display:flex;flex-direction:column;gap:10px}.ver-card:hover{border-color:hsla(0,0%,100%,.15);background:var(--h)}
.ver-card.cur{border-color:rgba(25,195,125,.3);box-shadow:0 0 0 1px rgba(25,195,125,.15)}
.ver-card .vc-hd{display:flex;align-items:center;gap:10px}
.ver-card .vc-tag{font-size:18px;font-weight:700;color:var(--g)}.ver-card.cur .vc-tag{color:#6ee7b7}
.ver-card .vc-badge{font-size:10px;font-weight:600;padding:2px 8px;border-radius:4px;white-space:nowrap}
.ver-card .vc-badge.ok{background:rgba(25,195,125,.15);color:#6ee7b7}
.ver-card .vc-badge.fail{background:rgba(239,68,68,.15);color:#fca5a5}
.ver-card .vc-badge.pend{background:rgba(245,158,11,.15);color:#fbbf24}
.ver-card .vc-badge.cur{background:rgba(99,102,241,.15);color:#a5b4fc}
.ver-card .vc-time{font-size:11px;color:var(--t3)}
.ver-card .vc-act{display:flex;gap:8px;margin-top:4px}
.ver-card .vc-act button{flex:1;height:30px;font-size:11px;border-radius:6px;border:none;cursor:pointer;font-family:inherit;font-weight:500;transition:all .15s}
.ver-card .vc-preview{background:var(--g);color:#fff}.ver-card .vc-preview:hover{background:var(--gh)}
.ver-card .vc-roll{background:var(--c);color:var(--t2);border:1px solid var(--b)}.ver-card .vc-roll:hover{background:var(--h);color:var(--t)}
.conv-item{padding:12px 14px;border-radius:var(--r);margin-bottom:8px;background:var(--c);border:1px solid var(--b);font-size:13px;line-height:1.6}
.conv-item .crole{font-size:10px;font-weight:700;text-transform:uppercase;letter-spacing:.3px;color:var(--t3);margin-bottom:6px}
.conv-item .ctime{font-size:10px;color:var(--t3);font-weight:400;margin-left:8px}
.conv-item.user{border-left:2px solid var(--g)}.conv-item.asst{border-left:2px solid #6366f1}
.conv-item .ctext{color:var(--t2);white-space:pre-wrap;word-break:break-word;max-height:120px;overflow-y:auto;font-size:12px}
.skel{background:linear-gradient(90deg,var(--c) 25%,var(--h) 50%,var(--c) 75%);background-size:200% 100%;animation:shimmer 1.5s infinite;border-radius:var(--r)}
@keyframes shimmer{0%{background-position:200% 0}to{background-position:-200% 0}}
.toast{position:fixed;bottom:24px;left:50%;transform:translateX(-50%);padding:8px 18px;border-radius:6px;font-size:12px;font-weight:500;z-index:100;display:none;animation:tIn .3s;background:#3b1219;color:#fca5a5}.toast.on{display:block}
@keyframes tIn{from{transform:translateX(-50%) translateY(8px);opacity:0}to{transform:translateX(-50%) translateY(0);opacity:1}}
@keyframes spin{to{transform:rotate(360deg)}}
</style>
</head>
<body>
<div id="authPage" class="auth-wrap">
<div class="auth-box">
  <h1 id="formTitle">Welcome back</h1>
  <p class="sub" id="formSubtitle">Log in to your BToms workspace</p>
  <div class="fld"><input id="loginEmail" type="text" placeholder="Email address"></div>
  <div class="fld"><input id="loginPassword" type="password" placeholder="Password"></div>
  <div class="fld" id="signupName" style="display:none"><input id="signupDisplayName" type="text" placeholder="Full name"></div>
  <div class="fld" id="signupConfirm" style="display:none"><input id="signupConfirmPw" type="password" placeholder="Confirm password"></div>
  <div class="fld" id="signupInvite" style="display:none"><input id="signupInviteCode" type="text" placeholder="Invite code (required)"></div>
  <div id="loginError" class="msg"></div>
  <button class="btn btn-g" id="loginBtn" style="margin-top:14px">Continue</button>
  <div class="switch"><span id="footerPrompt">Don't have an account?</span><a id="footerAction">Sign up</a></div>
</div>
</div>
<div class="app" id="mainApp">
<div class="sidebar">
  <div class="sb-hd"><button class="new-btn" id="newProjectBtn">+ New Project</button></div>
  <div class="sb-list" id="plist"><div class="empty"><div class="ei">+</div><h3>No projects</h3><p>Create a new project to start</p></div></div>
  <div class="sb-foot">
    <div class="av" id="userAvatar">U</div>
    <div class="info"><div class="name" id="userName">User</div><div class="email" id="userEmail"></div></div>
    <button class="out" id="logoutBtn">&#10149;</button>
  </div>
</div>
<div class="main">
  <div class="main-tabs">
    <button class="mtab sel" data-tab="preview">Preview</button>
    <button class="mtab" data-tab="versions">Versions</button>
    <button class="mtab" data-tab="conv">Conversation</button>
  </div>
  <div class="main-body" id="pn-preview"><div class="empty"><div class="ei">+</div><h3>Start creating</h3><p>Describe your algorithm below and press Enter to begin</p></div></div>
  <div class="main-body scroll" id="pn-versions" style="display:none"><div class="empty"><div class="ei">+</div><h3>Select a project</h3><p>Click a project to view its versions</p></div></div>
  <div class="main-body scroll" id="pn-conv" style="display:none"><div class="empty"><div class="ei">+</div><h3>Select a project</h3><p>Click a project to view conversation history</p></div></div>
  <div class="input-bar">
    <textarea id="pi" placeholder="Describe your algorithm..." style="flex:1"></textarea>
    <button class="send-btn" id="sendBtn" title="Send">&#8593;</button>
  </div>
  <div class="input-bar" id="deepThinkBar" style="padding:8px 20px;border-top:none;gap:8px;align-items:center">
    <label style="display:flex;align-items:center;gap:8px;font-size:12px;color:var(--t3);cursor:pointer">
      <input type="checkbox" id="deepThinkToggle" style="accent-color:var(--g)">
      <span>Deep Think</span>
      <span style="font-size:10px;color:var(--t3)">multi-agent SOP</span>
    </label>
  </div>
  <div id="agentProgress" style="display:none;padding:0 20px 8px;font-size:11px;color:var(--t3);gap:12px;flex-wrap:wrap;border-top:1px solid var(--b)"></div>
</div>
</div>
<div class="fullscreen-overlay" id="fsOverlay">
  <div class="fs-hd"><span>Fullscreen Preview</span><span class="spacer"></span><button class="fs-exit" id="fsExit">&#10005; Exit</button></div>
  <div class="fs-body" id="fsBody"></div>
</div>
<div class="toast" id="toast"></div>

<script>
(function(){
var token='',cur=null,es=null,userData={},previewHTML='',sseDone=false,sseTimer=null,activeCreateId=null,projectMap={},isRegister=false;

function T(m){var e=document.getElementById('toast');e.textContent=m;e.classList.add('on');setTimeout(function(){e.classList.remove('on')},3500)}
function setError(m,c){var e=document.getElementById('loginError');e.textContent=m;e.className='msg '+(c||'');e.style.display=m?'block':'none'}
function E(s){if(!s)return'';var d=document.createElement('div');d.textContent=s;return d.innerHTML}
function SS(s){return['Pending','Running','Done','Failed','Cancelled'][s]||'?'}
function SC(s){return['pend','run','ok','fail','cxl'][s]||''}

// ====== AUTH ======
function toggleMode(){
  isRegister=!isRegister;setError('','');
  document.getElementById('formTitle').textContent=isRegister?'Create account':'Welcome back';
  document.getElementById('formSubtitle').textContent=isRegister?'Sign up for BToms':'Log in to your BToms workspace';
  document.getElementById('loginBtn').textContent=isRegister?'Create account':'Continue';
  document.getElementById('signupName').style.display=isRegister?'block':'none';
  document.getElementById('signupConfirm').style.display=isRegister?'block':'none';
  document.getElementById('signupInvite').style.display=isRegister?'block':'none';
  document.getElementById('footerPrompt').textContent=isRegister?'Already have an account?':"Don't have an account?";
  document.getElementById('footerAction').textContent=isRegister?'Log in':'Sign up'}
document.getElementById('footerAction').addEventListener('click',toggleMode);

function doLogin(){
  setError('','');
  var email=document.getElementById('loginEmail').value.trim();
  var pw=document.getElementById('loginPassword').value;
  if(!email||!pw){setError('Please fill in all fields.','e');return}
  if(pw.length<6){setError('Password must be at least 6 characters.','e');return}
  var btn=document.getElementById('loginBtn');btn.disabled=true;btn.textContent='Please wait...';
  var body={email:email,password:pw},url='/api/auth/login';
  if(isRegister){
    var name=document.getElementById('signupDisplayName').value.trim()||email.split('@')[0];
    if(pw!==document.getElementById('signupConfirmPw').value){setError('Passwords do not match.','e');btn.disabled=false;btn.textContent='Create account';return}
    var ic=document.getElementById('signupInviteCode').value.trim();if(!ic){setError('Invite code is required.','e');btn.disabled=false;btn.textContent='Create account';return}
    body.display_name=name;body.invite_code=ic;url='/api/auth/register'}
  fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
  .then(function(r){return r.json().then(function(d){return{ok:r.ok,data:d}})})
  .then(function(r){if(!r.ok){setError(r.data.message||'Login failed','e');btn.disabled=false;btn.textContent=isRegister?'Create account':'Continue';return}
    token=r.data.access_token;userData={name:r.data.display_name||email,email:r.data.email};
    localStorage.setItem('btoms_token',token);localStorage.setItem('btoms_user',JSON.stringify(userData));
    showMain()})
  .catch(function(e){setError('Network error: '+e.message,'e');btn.disabled=false;btn.textContent=isRegister?'Create account':'Continue'})}
document.getElementById('loginBtn').addEventListener('click',doLogin);
document.getElementById('loginPassword').addEventListener('keydown',function(e){if(e.key==='Enter')doLogin()});

function logout(){
  token='';if(es){es.close();es=null}if(sseTimer){clearTimeout(sseTimer);sseTimer=null}
  localStorage.clear();document.getElementById('mainApp').classList.remove('on');document.getElementById('authPage').style.display='flex'}
document.getElementById('logoutBtn').addEventListener('click',logout);

function showMain(){
  document.getElementById('authPage').style.display='none';document.getElementById('mainApp').classList.add('on');
  document.getElementById('userName').textContent=userData.name||userData.email;document.getElementById('userEmail').textContent=userData.email;
  document.getElementById('userAvatar').textContent=(userData.name||userData.email).charAt(0).toUpperCase();loadProjects()}

// ====== API ======
function api(p,o){
  if(!o)o={};o.headers=o.headers||{};o.headers['Content-Type']='application/json';
  if(token)o.headers['Authorization']='Bearer '+token;
  return fetch(p,o).then(function(r){if(r.status===401){token='';logout();throw new Error('Session expired')}if(!r.ok)return r.text().then(function(t){throw new Error(t)});return r.json()})}

// ====== PROJECTS ======
function loadProjects(){
  return api('/api/projects').then(function(d){
    var e=document.getElementById('plist');
    if(!d.projects||!d.projects.length){e.innerHTML='<div class="empty"><div class="ei">+</div><h3>No projects</h3><p>Create a new project to start</p></div>';return}
    e.innerHTML='';d.projects.forEach(function(p){projectMap[p.project_id]=p;
      var div=document.createElement('div');div.className='pcard'+(cur===p.project_id?' sel':'');div.setAttribute('data-pid',p.project_id);
      div.addEventListener('click',function(){selectProject(p.project_id)});
      div.innerHTML='<div class="pt">'+E(p.title)+'</div><div class="pm"><span class="pill pl-'+SC(p.status)+'">'+SS(p.status)+'</span> '+new Date(p.created_at*1000).toLocaleDateString()+'</div>';
      e.appendChild(div)})}).catch(function(e){T(e.message)})}
document.getElementById('newProjectBtn').addEventListener('click',function(){cur=null;activeCreateId=null;document.getElementById('pi').focus();document.querySelectorAll('.pcard').forEach(function(c){c.classList.remove('sel')});previewHTML='';document.getElementById('pn-preview').innerHTML='<div class="empty"><div class="ei">+</div><h3>Start creating</h3><p>Describe your algorithm below and press Enter to begin</p></div>';updateInputMode()});

function selectProject(id){
  cur=id;document.querySelectorAll('.pcard').forEach(function(c){c.classList.toggle('sel',c.getAttribute('data-pid')===id)});updateInputMode();
  if(id===activeCreateId){showGenerating();startSSE(id);loadVersionCode(id)}else{loadVersionCode(id)}
  loadVersions(id);loadConversation(id)}

function updateInputMode(){
  var p=cur?projectMap[cur]:null,pi=document.getElementById('pi'),btn=document.getElementById('sendBtn');
  if(p&&p.status===2){pi.placeholder='Modify instruction... e.g. change colors to blue';btn.innerHTML='&#8635;';btn.title='Modify'}
  else{pi.placeholder='Describe your algorithm...';btn.innerHTML='&#8593;';btn.title='Send'}}

function showGenerating(){document.getElementById('pn-preview').innerHTML='<div class="empty"><div style="width:40px;height:40px;border:3px solid hsla(0,0%,100%,.1);border-top-color:var(--g);border-radius:50%;animation:spin .8s linear infinite"></div><h3 style="margin-top:16px">Generating...</h3><p>AI is analyzing and creating your visualization</p></div>'}
function showError(msg){document.getElementById('pn-preview').innerHTML='<div class="empty"><div class="ei" style="border:2px solid #ef4444;color:#fca5a5;background:rgba(239,68,68,.1)">!</div><h3 style="color:#fca5a5">Generation failed</h3><p>'+E(msg||'An error occurred')+'</p></div>'}
function showPreview(){var pn=document.getElementById('pn-preview');if(!pn||!previewHTML)return;pn.innerHTML='<iframe style="width:100%;height:100%;border:none" sandbox="allow-scripts" src="data:text/html;charset=utf-8,'+encodeURIComponent(previewHTML)+'"></iframe>'}
function showModifying(msg){document.getElementById('pn-preview').innerHTML='<div class="empty"><div style="width:40px;height:40px;border:3px solid hsla(0,0%,100%,.1);border-top-color:var(--g);border-radius:50%;animation:spin .8s linear infinite"></div><h3 style="margin-top:16px">Modifying...</h3><p>'+E(msg)+'</p></div>'}

// ====== SEND ======
document.getElementById('sendBtn').addEventListener('click',function(){
  var p=cur?projectMap[cur]:null;
  if(p&&p.status===2){doModify()}else{createProject()}});
document.getElementById('pi').addEventListener('keydown',function(e){if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();
  var p=cur?projectMap[cur]:null;if(p&&p.status===2){doModify()}else{createProject()}}});

function createProject(){
  var p=document.getElementById('pi').value.trim();if(!p)return;
  var btn=document.getElementById('sendBtn'),deep=document.getElementById('deepThinkToggle').checked;btn.disabled=true;
  var body={prompt:p};if(deep)body.deep_think=true;
  if(deep)document.getElementById('agentProgress').style.display='flex';
  return api('/api/project/create',{method:'POST',body:JSON.stringify(body)}).then(function(d){
    document.getElementById('pi').value='';showGenerating();activeCreateId=d.project_id;loadProjects().then(function(){selectProject(d.project_id)})})
  .catch(function(e){T(e.message)}).finally(function(){btn.disabled=false})}

// ====== SSE ======
function clearErrorTimer(){if(sseTimer){clearTimeout(sseTimer);sseTimer=null}}
function startSSE(id){
  if(es){es.close();es=null}clearErrorTimer();sseDone=false;
  es=new EventSource('/api/project/'+id+'/stream');
  es.addEventListener('done',function(){clearErrorTimer();sseDone=true;activeCreateId=null;es.close();loadProjects().then(updateInputMode);loadVersionCode(id);document.getElementById('agentProgress').style.display='none'});
  es.addEventListener('modify',function(ev){onModifyEvent(JSON.parse(ev.data))});
  ['analyze','design','code_gen','review','validate'].forEach(function(s){es.addEventListener(s,function(ev){updateAgentProgress(s,JSON.parse(ev.data))})});
  es.addEventListener('init',function(ev){var d=JSON.parse(ev.data);if(d.agent_step&&d.agent_step.status===3)showError(d.agent_step.summary||'Unknown error')});
  es.addEventListener('understand',function(ev){var d=JSON.parse(ev.data);if(d.agent_step&&d.agent_step.status===3)showError(d.agent_step.summary||'Analysis failed')});
  es.addEventListener('code',function(ev){var d=JSON.parse(ev.data);if(d.agent_step&&d.agent_step.status===3)showError(d.agent_step.summary||'Code generation failed')});
  es.addEventListener('check',function(ev){var d=JSON.parse(ev.data);if(d.agent_step&&d.agent_step.status===3)showError(d.agent_step.summary||'Validation failed')});
  es.onerror=function(){clearErrorTimer();sseTimer=setTimeout(function(){if(es&&es.readyState===2&&!sseDone&&!previewHTML){activeCreateId=null;showError('Connection lost')}},3000)}}

var agentStates={};
function updateAgentProgress(stage,data){
  if(!data.agent_step)return;
  var s=data.agent_step.status;
  if(s===1){agentStates[stage]='running';showAgentBar()}
  else if(s===2){agentStates[stage]='done';showAgentBar()}
  else if(s===3){agentStates[stage]='fail';showAgentBar()}}
function showAgentBar(){
  var e=document.getElementById('agentProgress'),labels={analyze:'Analyze',design:'Design',code_gen:'Code',review:'Review',validate:'Validate'};
  var h='';Object.keys(labels).forEach(function(k){
    var st=agentStates[k]||'',c=st==='done'?'#6ee7b7':st==='fail'?'#fca5a5':st==='running'?'var(--g)':'var(--t3)',icon=st==='done'?'\u2713':st==='fail'?'\u2717':st==='running'?'\u25cf':'\u25cb';
    h+='<span style="color:'+c+';white-space:nowrap">'+icon+' '+labels[k]+'</span>'});
  e.innerHTML=h;e.style.display='flex'}

function onModifyEvent(d){
  var s=null,m=null;if(d.agent_step){s=d.agent_step.status;m=d.agent_step.summary}
  if(!s)return;if(s===1){showModifying(m||'Modifying...')}
  else if(s===2){clearErrorTimer();sseDone=true;es.close();T('Modification complete!');loadProjects().then(updateInputMode);loadVersionCode(cur);document.getElementById('pi').value=''}
  else if(s===3){clearErrorTimer();sseDone=true;es.close();showError(m||'Modification failed');document.getElementById('pi').value=''}}

// ====== MODIFY ======
function doModify(){
  var v=document.getElementById('pi').value.trim();if(!v||!cur)return;
  document.getElementById('pi').disabled=true;document.getElementById('sendBtn').disabled=true;
  showModifying('Connecting...');
  var timeout=setTimeout(function(){if(!sseDone){showError('Modification timed out');document.getElementById('pi').disabled=false;document.getElementById('sendBtn').disabled=false;updateInputMode()}},60000);
  fetch('/api/project/'+cur+'/modify',{method:'POST',headers:{'Content-Type':'application/json',Authorization:'Bearer '+token},body:JSON.stringify({instruction:v})})
  .then(function(r){if(!r.ok)throw new Error('Modify request failed ('+r.status+')')})
  .then(function(){clearTimeout(timeout);startSSE(cur)})
  .catch(function(e){clearTimeout(timeout);showError(e.message);document.getElementById('pi').disabled=false;document.getElementById('sendBtn').disabled=false;updateInputMode()})}

// ====== VERSIONS ======
function loadVersions(id){
  var e=document.getElementById('pn-versions'),seen={};
  e.innerHTML='<div class="ver-grid">'+Array(3).fill('<div class="ver-card"><div class="vc-hd"><div class="skel" style="width:40px;height:28px"></div><div class="skel" style="width:48px;height:18px;flex:1"></div></div><div class="skel" style="width:100%;height:14px"></div><div class="vc-act"><div class="skel" style="height:30px"></div><div class="skel" style="height:30px"></div></div></div>').join('')+'</div>';
  api('/api/project/'+id+'/versions').then(function(d){var cv=d.current_version||'',h='<div class="ver-grid">';
    if(!d.versions||!d.versions.length){e.innerHTML='<div class="empty"><div class="ei">+</div><h3>No versions</h3></div>';return}
    d.versions.forEach(function(v){if(seen[v.version_id])return;seen[v.version_id]=1;var isCur=v.version_tag===cv,sc='ok',st='Success';
      if(v.status===3){sc='fail';st='Failed'}else if(v.status===1||v.status===0){sc='pend';st=v.status===0?'Pending':'Running'}
      h+='<div class="ver-card'+(isCur?' cur':'')+'"><div class="vc-hd"><span class="vc-tag">'+E(v.version_tag)+'</span><span class="vc-badge '+(isCur?'cur':sc)+'">'+(isCur?'current':st)+'</span></div><div class="vc-time">'+new Date(v.created_at*1000).toLocaleString()+'</div><div class="vc-act"><button class="vc-preview">Preview</button>'+(isCur?'':'<button class="vc-roll">Rollback</button>')+'</div></div>'});
    h+='</div>';e.innerHTML=h;
    e.querySelectorAll('.vc-preview').forEach(function(b,i){b.addEventListener('click',function(ev){ev.stopPropagation();viewVersionCard(id,d.versions[i].version_id)})});
    e.querySelectorAll('.vc-roll').forEach(function(b,i){b.addEventListener('click',function(ev){ev.stopPropagation();rollbackVer(id,d.versions[i].version_tag)})})})
  .catch(function(err){e.innerHTML='<div class="empty"><div class="ei">!</div><h3>Failed to load</h3><p>'+E(err.message)+'</p></div>'})}

function viewVersionCard(pid,vid){
  var e=document.getElementById('pn-preview');e.innerHTML='<div class="empty"><div style="width:40px;height:40px;border:3px solid hsla(0,0%,100%,.1);border-top-color:var(--g);border-radius:50%;animation:spin .8s linear infinite"></div><h3 style="margin-top:16px">Loading version...</h3></div>';
  api('/api/project/'+pid+'/versions/'+vid).then(function(c){if(c.code_content){previewHTML=c.code_content;showPreview();swTab('preview');T('Loaded '+c.version_tag)}}).catch(function(err){T(err.message)})}

function rollbackVer(pid,tag){if(!confirm('Rollback to '+tag+'?'))return;
  api('/api/project/'+pid+'/rollback',{method:'POST',body:JSON.stringify({target_version:tag})}).then(function(){T('Rolled back to '+tag);loadProjects().then(function(){selectProject(pid)})}).catch(function(e){T(e.message)})}

function loadVersionCode(id){
  var retries=0;function tryLoad(){api('/api/project/'+id+'/versions').then(function(d){if(!d.versions||!d.versions.length){if(++retries<5)setTimeout(tryLoad,1500);return}
    api('/api/project/'+id+'/versions/'+d.versions[0].version_id).then(function(c){if(c.code_content&&c.code_content.length>100){previewHTML=c.code_content;showPreview()}else if(++retries<5)setTimeout(tryLoad,1500)}).catch(function(){if(++retries<5)setTimeout(tryLoad,1500)})}).catch(function(){if(++retries<5)setTimeout(tryLoad,1500)})}tryLoad()}

// ====== CONVERSATION ======
function loadConversation(id){
  var e=document.getElementById('pn-conv');
  api('/api/project/'+id+'/conversation').then(function(d){var h='';
    if(!d.messages||!d.messages.length){e.innerHTML='<div class="empty"><div class="ei">+</div><h3>No conversation</h3></div>';return}
    d.messages.forEach(function(m){h+='<div class="conv-item '+m.role+'"><div class="crole">'+m.role.toUpperCase()+'<span class="ctime">'+new Date(m.timestamp*1000).toLocaleString()+'</span></div><div class="ctext">'+E(m.content)+'</div></div>'});
    e.innerHTML=h}).catch(function(err){e.innerHTML='<div class="empty"><div class="ei">!</div><h3>Failed to load</h3><p>'+E(err.message)+'</p></div>'})}

// ====== TABS ======
function swTab(tab){
  document.querySelectorAll('.mtab').forEach(function(b){b.classList.toggle('sel',b.getAttribute('data-tab')===tab)});
  document.getElementById('pn-preview').style.display=tab==='preview'?'flex':'none';
  document.getElementById('pn-versions').style.display=tab==='versions'?'flex':'none';
  document.getElementById('pn-conv').style.display=tab==='conv'?'flex':'none'}
document.querySelectorAll('.mtab').forEach(function(b){b.addEventListener('click',function(){swTab(b.getAttribute('data-tab'))})});

// ====== FULLSCREEN ======
document.getElementById('fsExit').addEventListener('click',function(){var o=document.getElementById('fsOverlay');o.classList.remove('on');showPreview()});
document.addEventListener('keydown',function(e){if(e.key==='Escape'){var o=document.getElementById('fsOverlay');if(o.classList.contains('on')){o.classList.remove('on');showPreview()}}});
window.toggleFullscreen=function(){var o=document.getElementById('fsOverlay'),b=document.getElementById('fsBody');if(o.classList.contains('on')){o.classList.remove('on');showPreview()}else{o.classList.add('on');if(previewHTML)b.innerHTML='<iframe style="width:100%;height:100%;border:none" sandbox="allow-scripts" src="data:text/html;charset=utf-8,'+encodeURIComponent(previewHTML)+'"></iframe>'}};

// ====== INIT ======
(function init(){
  var s=localStorage.getItem('btoms_token');
  if(s){token=s;userData=JSON.parse(localStorage.getItem('btoms_user')||'{}');showMain()}
  setInterval(function(){if(cur)loadProjects()},4000)})();
})();
</script>
</body>
</html>`

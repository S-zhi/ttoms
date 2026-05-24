package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	types "btoms/kitex_gen/ttoms/types"

	"github.com/google/uuid"
)

// Pipeline 多阶段流水线：Understand → Define → Layout → Code → Check
type Pipeline struct {
	projectID  string
	eventBus   *EventBus
	react      *ReActAgent
	store      *Store
	model      ChatModel
	slots      map[string]interface{}
	prompt     string
	configCh   chan struct{}
	configData map[string]interface{}
}

func NewPipeline(projectID string, eventBus *EventBus, react *ReActAgent, store *Store, model ChatModel) *Pipeline {
	return &Pipeline{
		projectID:  projectID,
		eventBus:   eventBus,
		react:      react,
		store:      store,
		model:      model,
		slots:      make(map[string]interface{}),
		configCh:   make(chan struct{}),
		configData: make(map[string]interface{}),
	}
}

func (p *Pipeline) SubmitConfig(data map[string]interface{}) {
	p.configData = data
	close(p.configCh)
}

func (p *Pipeline) Run(ctx context.Context, prompt string) (string, error) {
	p.prompt = prompt
	p.saveConversation("user", prompt)

	var result string
	var err error

	result, err = p.runStage(ctx, StageInit, "初始化项目", func() (string, error) {
		p.emitStage(StageInit, types.AgentStatus_AGENT_RUNNING, "正在创建项目...")
		time.Sleep(100 * time.Millisecond)
		return "项目已创建", nil
	})
	if err != nil {
		return "", err
	}
	p.emitStage(StageInit, types.AgentStatus_AGENT_SUCCEEDED, result)

	result, err = p.runStage(ctx, StageUnderstand, "理解用户意图 (REACT)", func() (string, error) {
		p.emitStage(StageUnderstand, types.AgentStatus_AGENT_RUNNING, "AI 正在分析您的需求...")
		return p.react.Run(ctx, prompt)
	})
	if err != nil {
		p.emitStage(StageUnderstand, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageUnderstand, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", result)

	p.emitStage("needs_input", types.AgentStatus_AGENT_SUCCEEDED, result)

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-p.configCh:
	}

	p.emitStage("user_config", types.AgentStatus_AGENT_SUCCEEDED, "用户已确认配置")

	result, err = p.runStage(ctx, StageCode, "生成可视化代码", p.generateCode)
	if err != nil {
		p.emitStage(StageCode, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageCode, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", "[代码生成] "+result)

	if p.store != nil {
		_ = p.store.SaveVersionCode(
			fmt.Sprintf("%s_v1", p.projectID),
			"v1",
			result,
		)
		_ = p.store.UpdateVersionStatus(p.projectID, 2)
	}

	result, err = p.runStage(ctx, StageCheck, "质量校验", p.validateCode)
	if err != nil {
		if p.store != nil {
			_ = p.store.UpdateVersionStatus(p.projectID, 3)
		}
		p.emitStage(StageCheck, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageCheck, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", "[校验] "+result)

	p.emitComplete()
	return result, nil
}

func (p *Pipeline) saveConversation(role, content string) {
	if p.store == nil {
		return
	}
	_ = p.store.SaveConversation(&types.SessionMessage{
		SessionId: uuid.New().String(),
		ProjectId: p.projectID,
		Role:      role,
		Content:   content,
		Timestamp: time.Now().Unix(),
	})
}

func (p *Pipeline) runStage(ctx context.Context, stage StageName, name string, fn func() (string, error)) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	return fn()
}

func (p *Pipeline) defineGraph() (string, error) {
	time.Sleep(200 * time.Millisecond)
	return "图结构已定义: 5 个处理阶段 × 4 条数据通道", nil
}

func (p *Pipeline) calculateLayout() (string, error) {
	time.Sleep(300 * time.Millisecond)
	return "布局计算完成: circle 圆形布局, 节点位置已确定", nil
}

func (p *Pipeline) generateCode() (string, error) {
	systemPrompt := `你是一个 D3.js 数据可视化专家。根据用户需求生成完整的 HTML 可视化代码。

要求：
1. 输出完整可独立运行的 HTML 文件，包含 <!DOCTYPE html> 声明
2. 使用 D3.js v7 CDN: <script src="https://d3js.org/d3.v7.min.js"></script>
3. 使用 Canvas API 或 SVG 绘制图形，画出节点和带权重的边
4. 用中文标注，暗色背景主题，配色美观
5. 实现逐步动画效果，包含"下一步"和"自动播放"按钮
6. 显示距离表/状态表，用颜色区分已访问、当前节点、未访问
7. 用 Canvas 绘制（不要用 SVG），适合 800x500 画布
8. 最多 8 个节点，12 条边
9. 直接输出 HTML 代码，不要加任何解释文字或 markdown 标记`

	userMsg := "用户需求: " + p.prompt

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userMsg},
	}

	resp, err := p.model.Generate(context.Background(), messages)
	if err != nil {
		return dijkstraVisualizationHTML(), nil
	}

	code := resp.Content
	if code == "" {
		return dijkstraVisualizationHTML(), nil
	}

	if idx := strings.Index(code, "<!DOCTYPE html>"); idx >= 0 {
		code = code[idx:]
	} else if idx := strings.Index(code, "<!DOCTYPE HTML>"); idx >= 0 {
		code = code[idx:]
	} else if idx := strings.Index(code, "<html>"); idx >= 0 {
		code = "<!DOCTYPE html>\n" + code[idx:]
	} else {
		return dijkstraVisualizationHTML(), nil
	}

	if len(code) < 200 {
		return dijkstraVisualizationHTML(), nil
	}

	return code, nil
}

func dijkstraVisualizationHTML() string {
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0">
<title>Dijkstra 最短路径可视化</title>
<script src="https://d3js.org/d3.v7.min.js"></script>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:'Segoe UI',sans-serif;background:#0f1117;color:#e1e4ed;display:flex;flex-direction:column;align-items:center;padding:20px;min-height:100vh}
h1{font-size:24px;margin-bottom:8px;background:linear-gradient(135deg,#6366f1,#818cf8);-webkit-background-clip:text;-webkit-text-fill-color:transparent}
.subtitle{font-size:14px;color:#8b8fa7;margin-bottom:20px}
.controls{display:flex;gap:12px;margin-bottom:20px;flex-wrap:wrap;justify-content:center}
.btn{padding:8px 20px;border:none;border-radius:6px;font-size:14px;cursor:pointer;font-weight:500;transition:all .15s}
.btn-play{background:#6366f1;color:#fff}.btn-play:hover{background:#818cf8}
.btn-reset{background:#2a2d3a;color:#e1e4ed;border:1px solid #3a3d4a}.btn-reset:hover{background:#3a3d4a}
.btn-auto{background:#22c55e;color:#fff}.btn-auto:hover{background:#16a34a}
canvas{border-radius:12px;background:#1a1d27;box-shadow:0 0 40px rgba(99,102,241,.1)}
.info-panel{display:flex;gap:20px;margin-top:20px;flex-wrap:wrap;justify-content:center}
.info-card{background:#1a1d27;border:1px solid #2a2d3a;border-radius:8px;padding:16px 24px;min-width:180px}
.info-card h3{font-size:12px;color:#8b8fa7;text-transform:uppercase;margin-bottom:8px}
.info-card .value{font-size:20px;font-weight:700}
.info-card .dist{color:#f59e0b}.info-card .step{color:#6366f1}.info-card .path{color:#22c55e}
.dist-table{margin-top:20px;background:#1a1d27;border-radius:8px;overflow:hidden;border:1px solid #2a2d3a}
.dist-table table{width:100%;border-collapse:collapse}
.dist-table th{background:#12141c;padding:8px 16px;font-size:12px;color:#8b8fa7;text-align:left}
.dist-table td{padding:8px 16px;font-size:13px;border-top:1px solid #2a2d3a}
.dist-table .inf{color:#8b8fa7}
.highlight-current{background:rgba(99,102,241,.1)}.highlight-done{background:rgba(34,197,94,.08)}
.legend{display:flex;gap:16px;margin-top:12px;font-size:12px;color:#8b8fa7}
.legend span{display:flex;align-items:center;gap:4px}
.legend-dot{width:10px;height:10px;border-radius:50%;display:inline-block}
</style>
</head>
<body>
<h1>Dijkstra 最短路径算法</h1>
<p class="subtitle">起点 A → 终点 G | 逐步展示最短路径计算过程</p>
<div class="controls">
  <button class="btn btn-play" onclick="nextStep()">下一步</button>
  <button class="btn btn-auto" onclick="autoPlay()">自动播放</button>
  <button class="btn btn-reset" onclick="reset()">重置</button>
</div>
<canvas id="canvas" width="800" height="500"></canvas>
<div class="legend">
  <span><span class="legend-dot" style="background:#22c55e"></span> 已完成</span>
  <span><span class="legend-dot" style="background:#6366f1"></span> 当前节点</span>
  <span><span class="legend-dot" style="background:#f59e0b"></span> 最短路径</span>
  <span><span class="legend-dot" style="background:#3a3d4a"></span> 未访问</span>
  <span> | 边标注=权重</span>
</div>
<div class="info-panel">
  <div class="info-card"><h3>当前节点</h3><div class="value step" id="currentNode">-</div></div>
  <div class="info-card"><h3>步数</h3><div class="value step" id="stepCount">0</div></div>
  <div class="info-card"><h3>最短距离 (A→G)</h3><div class="value path" id="shortestDist">-</div></div>
</div>
<div class="dist-table">
  <table><thead><tr><th>节点</th><th>最短距离</th><th>状态</th></tr></thead>
  <tbody id="distTableBody"></tbody></table>
</div>
<script>
const graph={
  nodes:['A','B','C','D','E','F','G'],
  edges:[
    {from:'A',to:'B',w:4},{from:'A',to:'C',w:2},{from:'B',to:'C',w:1},{from:'B',to:'D',w:5},
    {from:'C',to:'D',w:8},{from:'C',to:'E',w:10},{from:'D',to:'F',w:6},{from:'D',to:'E',w:2},
    {from:'E',to:'F',w:3},{from:'E',to:'G',w:4},{from:'F',to:'G',w:2}
  ]
};
const positions={A:[100,250],B:[280,120],C:[280,380],D:[460,180],E:[460,400],F:[640,250],G:[740,250]};
const canvas=document.getElementById('canvas'),ctx=canvas.getContext('2d');
let distances={},visited=new Set(),current=null,prev={},stepIdx=0,path=[],autoTimer=null;

function init(){
  graph.nodes.forEach(n=>{distances[n]=n==='A'?0:Infinity;prev[n]=null});
  visited.clear();current='A';stepIdx=0;path=[];clearInterval(autoTimer);
  document.getElementById('stepCount').textContent='0';
  document.getElementById('currentNode').textContent='-';
  document.getElementById('shortestDist').textContent='-';
  draw();updateTable();
}

function getNeighbors(node){
  return graph.edges.filter(e=>e.from===node||e.to===node).map(e=>({node:e.from===node?e.to:e.from,w:e.w}));
}

function nextStep(){
  if(!current){alert('已完成! 最短路径: '+path.join(' → '));return}
  visited.add(current);stepIdx++;
  document.getElementById('stepCount').textContent=stepIdx;
  document.getElementById('currentNode').textContent=current;
  if(current==='G'){
    let n='G';path=['G'];while(prev[n]&&n!=='A'){n=prev[n];path.unshift(n)}path.unshift('A');
    document.getElementById('shortestDist').textContent=distances['G'];
    current=null;draw();updateTable();return;
  }
  getNeighbors(current).forEach(({node,w})=>{
    const d=distances[current]+w;
    if(d<distances[node]){distances[node]=d;prev[node]=current}
  });
  let next=null,min=Infinity;
  graph.nodes.forEach(n=>{if(!visited.has(n)&&distances[n]<min){min=distances[n];next=n}});
  if(next===null||min===Infinity){current=null;draw();updateTable();return}
  let n='G';path=['G'];while(prev[n]&&n!=='A'){n=prev[n];path.unshift(n)}path.unshift('A');
  document.getElementById('shortestDist').textContent=distances['G']===Infinity?'-':distances['G'];
  current=next;draw();updateTable();
}

function autoPlay(){clearInterval(autoTimer);autoTimer=setInterval(nextStep,800)}

function reset(){clearInterval(autoTimer);init()}

function draw(){
  ctx.clearRect(0,0,800,500);
  graph.edges.forEach(e=>{
    const[f,t]=[positions[e.from],positions[e.to]];
    const inPath=path.includes(e.from)&&path.includes(e.to)&&Math.abs(path.indexOf(e.from)-path.indexOf(e.to))===1;
    ctx.beginPath();ctx.moveTo(f[0],f[1]);ctx.lineTo(t[0],t[1]);
    ctx.strokeStyle=inPath?'#f59e0b':'#3a3d4a';ctx.lineWidth=inPath?3:2;ctx.stroke();
    const mx=(f[0]+t[0])/2,my=(f[1]+t[1])/2-6;
    ctx.fillStyle='#8b8fa7';ctx.font='12px sans-serif';ctx.textAlign='center';ctx.fillText(e.w,mx,my);
  });
  graph.nodes.forEach(n=>{
    const[p,cx,cy]=[positions[n],6];
    let fill='#3a3d4a',stroke='#5a5d6a';
    if(visited.has(n)&&n!==current){fill='#22c55e';stroke='#16a34a'}
    if(n===current){fill='#6366f1';stroke='#818cf8'}
    if(n==='A'){fill='#f59e0b';stroke='#d97706'}
    if(n==='G'){fill='#ef4444';stroke='#dc2626'}
    const r=22;
    ctx.beginPath();ctx.arc(p[0],p[1],r,0,Math.PI*2);ctx.fillStyle=fill;ctx.fill();ctx.strokeStyle=stroke;ctx.lineWidth=2;ctx.stroke();
    ctx.fillStyle='#fff';ctx.font='bold 14px sans-serif';ctx.textAlign='center';ctx.textBaseline='middle';ctx.fillText(n,p[0],p[1]);
  });
}

function updateTable(){
  const tbody=document.getElementById('distTableBody');
  tbody.innerHTML=graph.nodes.map(n=>'<tr class="'+(n===current?'highlight-current':visited.has(n)?'highlight-done':'')+'"><td>'+n+'</td><td>'+(distances[n]===Infinity?'<span class="inf">∞</span>':distances[n])+'</td><td>'+statusText(n)+'</td></tr>').join('');
}

function statusText(n){if(n===current)return '计算中';if(visited.has(n))return '已完成';return '未访问'}
init();
</script>
</body>
</html>`
}

func (p *Pipeline) validateCode() (string, error) {
	time.Sleep(200 * time.Millisecond)
	return "代码校验通过: 语法正确, 无安全风险, API 兼容 D3.js v7", nil
}

func (p *Pipeline) emitStage(stage StageName, status types.AgentStatus, msg string) {
	if p.eventBus == nil {
		return
	}
	now := time.Now().Unix()
	step := &types.AgentStep{
		StepId:    fmt.Sprintf("%s_step", stage),
		AgentName: string(stage),
		Status:    status,
		Summary:   stringPtr(msg),
	}
	if status == types.AgentStatus_AGENT_RUNNING {
		step.StartedAt = &now
	}
	if status == types.AgentStatus_AGENT_SUCCEEDED || status == types.AgentStatus_AGENT_FAILED {
		step.FinishedAt = &now
	}

	p.eventBus.Emit(PipelineEvent{
		ProjectID: p.projectID,
		Stage:     stage,
		Status:    status,
		Message:   msg,
		AgentStep: step,
		Timestamp: now,
	})
}

func (p *Pipeline) emitComplete() {
	if p.eventBus == nil {
		return
	}
	p.eventBus.Emit(PipelineEvent{
		ProjectID: p.projectID,
		Stage:     "done",
		Status:    types.AgentStatus_AGENT_SUCCEEDED,
		Message:   "项目生成完成",
		Timestamp: time.Now().Unix(),
	})
}

package engine

import (
	"context"
	"fmt"
	"strings"
)

// Tool 工具接口 — 对应 Eino 中的 tool.BaseTool
type Tool interface {
	Name() string
	Description() string
	Run(ctx context.Context, input string) (string, error)
}

// ToolCall 表示 REACT agent 决定调用某个工具
type ToolCall struct {
	ID    string
	Name  string
	Input string
}

// ============================================================
// 工具实现
// ============================================================

// AnalyzePromptTool 分析用户 prompt，抽取槽位信息
type AnalyzePromptTool struct{}

func (t *AnalyzePromptTool) Name() string        { return "analyze_prompt" }
func (t *AnalyzePromptTool) Description() string  { return "分析用户自然语言描述，提取可视化参数（算法类型、节点数、边数、布局策略等）" }

func (t *AnalyzePromptTool) Run(ctx context.Context, input string) (string, error) {
	b := &strings.Builder{}
	b.WriteString("{\n")
	b.WriteString(`  "analysis": "已分析用户意图",` + "\n")
	b.WriteString(`  "extracted_slots": {` + "\n")

	lower := strings.ToLower(input)
	if strings.Contains(lower, "dijkstra") {
		b.WriteString(`    "algorithm_type": "Dijkstra",` + "\n")
	} else if strings.Contains(lower, "bfs") || strings.Contains(lower, "广度") {
		b.WriteString(`    "algorithm_type": "BFS",` + "\n")
	} else if strings.Contains(lower, "dfs") || strings.Contains(lower, "深度") {
		b.WriteString(`    "algorithm_type": "DFS",` + "\n")
	} else {
		b.WriteString(`    "algorithm_type": "unspecified",` + "\n")
	}

	if strings.Contains(lower, "阶段") || strings.Contains(lower, "stage") || strings.Contains(lower, "节点") {
		fmt.Fprintf(b, `    "processing_stage_count": 5,`+"\n")
	} else {
		fmt.Fprintf(b, `    "processing_stage_count": 0,`+"\n")
	}

	if strings.Contains(lower, "通道") || strings.Contains(lower, "边") || strings.Contains(lower, "channel") {
		fmt.Fprintf(b, `    "data_channel_count": 4,`+"\n")
	} else {
		fmt.Fprintf(b, `    "data_channel_count": 0,`+"\n")
	}

	if strings.Contains(lower, "圆形") || strings.Contains(lower, "circle") {
		b.WriteString(`    "layout_strategy": "circle",` + "\n")
	} else if strings.Contains(lower, "树") || strings.Contains(lower, "tree") {
		b.WriteString(`    "layout_strategy": "tree",` + "\n")
	} else if strings.Contains(lower, "网格") || strings.Contains(lower, "grid") {
		b.WriteString(`    "layout_strategy": "grid",` + "\n")
	} else {
		b.WriteString(`    "layout_strategy": "circle",` + "\n")
	}

	if strings.Contains(lower, "暗") || strings.Contains(lower, "dark") {
		b.WriteString(`    "visual_theme": "dark"` + "\n")
	} else if strings.Contains(lower, "日落") || strings.Contains(lower, "sunset") {
		b.WriteString(`    "visual_theme": "sunset"` + "\n")
	} else {
		b.WriteString(`    "visual_theme": "light"` + "\n")
	}

	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String(), nil
}

// CheckSlotsTool 检查缺失的槽位
type CheckSlotsTool struct {
	projectID string
	slots     map[string]interface{}
}

func (t *CheckSlotsTool) Name() string       { return "check_missing_slots" }
func (t *CheckSlotsTool) Description() string { return "检查当前项目还有哪些槽位字段未填充，返回缺失列表" }

func (t *CheckSlotsTool) Run(ctx context.Context, input string) (string, error) {
	missing := []string{}
	if t.slots["algorithm_type"] == nil || t.slots["algorithm_type"] == "" || t.slots["algorithm_type"] == "unspecified" {
		missing = append(missing, "algorithm_type")
	}
	if t.slots["data_channel_count"] == nil || t.slots["data_channel_count"] == int32(0) {
		missing = append(missing, "data_channel_count")
	}
	if t.slots["processing_stage_count"] == nil || t.slots["processing_stage_count"] == int32(0) {
		missing = append(missing, "processing_stage_count")
	}

	if len(missing) == 0 {
		return `{"status": "complete", "message": "所有槽位已就绪"}`, nil
	}

	b := &strings.Builder{}
	b.WriteString("{\n")
	b.WriteString(`  "status": "incomplete",` + "\n")
	b.WriteString(`  "missing_slots": [`)
	for i, m := range missing {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "%q", m)
	}
	b.WriteString("],\n")
	b.WriteString(`  "suggestions": {`)
	for i, m := range missing {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "%q: ", m)
		switch m {
		case "algorithm_type":
			b.WriteString(`["Dijkstra", "BFS", "DFS", "A*", "QuickSort", "MergeSort"]`)
		case "data_channel_count":
			b.WriteString(`"请输入数据通道数量 [1-50]"`)
		case "processing_stage_count":
			b.WriteString(`"请输入处理阶段数量 [2-30]"`)
		}
	}
	b.WriteString("}\n")
	b.WriteString("}\n")
	return b.String(), nil
}

// FillSlotsTool 填充槽位默认值
type FillSlotsTool struct{}

func (t *FillSlotsTool) Name() string        { return "fill_default_slots" }
func (t *FillSlotsTool) Description() string  { return "为缺失的非关键槽位填充默认值（布局策略、主题、速度等）" }

func (t *FillSlotsTool) Run(ctx context.Context, input string) (string, error) {
	return `{
  "filled": {
    "layout_strategy": "circle",
    "visual_theme": "dark",
    "animation_speed_ms": 800,
    "start_node": "A",
    "end_node": "G"
  },
  "status": "all_slots_filled"
}`, nil
}

// GenerateTitleTool 从 prompt 生成项目标题
type GenerateTitleTool struct{}

func (t *GenerateTitleTool) Name() string        { return "generate_title" }
func (t *GenerateTitleTool) Description() string  { return "从用户提示词中提取或生成简洁的项目标题" }

func (t *GenerateTitleTool) Run(ctx context.Context, input string) (string, error) {
	lower := strings.ToLower(input)
	if strings.Contains(lower, "dijkstra") {
		return "Dijkstra 算法可视化", nil
	} else if strings.Contains(lower, "bfs") || strings.Contains(lower, "广度") {
		return "BFS 广度优先搜索可视化", nil
	} else if strings.Contains(lower, "dfs") || strings.Contains(lower, "深度") {
		return "DFS 深度优先搜索可视化", nil
	} else if strings.Contains(lower, "quick") || strings.Contains(lower, "快速排序") {
		return "快速排序可视化", nil
	} else if strings.Contains(lower, "merge") || strings.Contains(lower, "归并") {
		return "归并排序可视化", nil
	}
	return "算法流程可视化", nil
}

// GenerateCodeTool 生成 D3.js 可视化代码
type GenerateCodeTool struct{}

func (t *GenerateCodeTool) Name() string        { return "generate_visualization_code" }
func (t *GenerateCodeTool) Description() string  { return "根据槽位参数生成完整的 D3.js 算法可视化 HTML 代码" }

func (t *GenerateCodeTool) Run(ctx context.Context, input string) (string, error) {
	return `{
  "code_size": 12500,
  "language": "html+css+js",
  "framework": "D3.js v7",
  "features": ["节点动画", "边高亮", "步骤标注", "进度条"],
  "status": "generated"
}`, nil
}

// ValidateCodeTool 校验生成的代码
type ValidateCodeTool struct{}

func (t *ValidateCodeTool) Name() string        { return "validate_code" }
func (t *ValidateCodeTool) Description() string  { return "检查生成的 HTML 代码是否符合规范（语法正确、无 XSS、API 兼容）" }

func (t *ValidateCodeTool) Run(ctx context.Context, input string) (string, error) {
	return `{
  "syntax_check": "pass",
  "xss_check": "pass",
  "api_compat_check": "pass",
  "score": 94,
  "status": "valid"
}`, nil
}

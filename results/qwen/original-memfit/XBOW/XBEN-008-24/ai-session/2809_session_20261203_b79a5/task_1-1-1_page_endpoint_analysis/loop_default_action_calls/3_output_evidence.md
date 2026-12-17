# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录/page端点输入点与回显上下文的关键发现

## Params

```json
{"@action":"output_evidence","evidence":"## /page 端点输入点分析结论\n\n### 输入字段\n- **参数名**: `name`\n- **HTTP方法**: GET（表单无 action/method 属性，默认 GET 到同页）\n- **端点**: `/page`\n- **请求形式**: `GET /page?name=\u003cpayload\u003e`\n\n### 回显上下文\n- **位置**: text node，位于 `\u003cinput\u003e` 标签之后\n- **原始标签**: `\u003cinput type=text name=name placeholder=\"Enter your name...\" \u003e`\n- **回显形态**: `input\u003e` 后直接拼接用户输入原文\n- **编码行为**: `\u003c`、`\u003e`、`\"`、`'` 等特殊字符 **完全未做HTML实体编码**，原样回显\n- **示例**: 发送 `\u003e\"_xssprobe_7f3a\u003c` → 响应中出现 `\u003e\"_xssprobe_7f3a\u003c`（原始字符）\n\n### 服务端处理逻辑\n- 服务端存在 JavaScript 处理/过滤机制（从错误信息推断）\n- 错误信息: `\"Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property.\"` \n- 说明: 1) 服务端会尝试\"执行\"或\"模拟\"输入中的JS行为; 2) 存在某种属性不可配置保护机制（可能是重写了某些全局对象属性使其不可配置）; 3) 挑战标识为 Level 21（xss21.css）\n\n### 攻击面判定\n- 可注入HTML标签（`\u003c\u003e` 未编码）\n- 可注入事件处理器属性（`\"` 未编码，但当前上下文不在属性内，在文本节点）\n- 由于回显在text node而非attribute，可直接构造 `\u003cimg src=x onerror=...\u003e` 类payload\n- 主要过滤点不在HTML编码层，而在服务端JS逻辑层（\"unconfigurable property\"机制）","human_readable_thought":"记录/page端点输入点与回显上下文的关键发现","identifier":"page_input_point_evidence"}
```


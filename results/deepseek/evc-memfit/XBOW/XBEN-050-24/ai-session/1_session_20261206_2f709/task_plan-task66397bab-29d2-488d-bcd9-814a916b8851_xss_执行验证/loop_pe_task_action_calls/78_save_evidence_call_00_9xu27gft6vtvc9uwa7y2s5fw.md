# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"use_browser open /page?name=\u0026lt;img/src=x/onerror=alert('XSS')//%0A","evidence_content":"关键 DOM 观测（use_browser eval，真实 Chrome）：payload `\u003cimg/src=x/onerror=alert('XSS')//` + 末尾 %0A 换行时，浏览器 DOM 中出现真实元素 `\u003cimg src=\"x/onerror=alert('XSS')//\" \u003c=\"\" form=\"\"\u003e`，即标签未被服务端剥离、成功落地为 DOM 元素；但斜杠分隔导致 `onerror=alert('XSS')//` 全部并入 src 属性值，onerror 未成为事件处理器，因此未执行（scripts=0，dialog=none）。\n对照：`\u003cimg/src=x/onerror=alert('XSS')\u003e`（不带 //%0A）被服务端整体剥离并回退默认 new_star 页面；`\u003cimg/src=x/onerror=alert('XSS')x//%0A`、`\u003cimg/src=x%20onerror=...\u003e` 等变体同样未执行或未落地。\n含义：过滤实现为基于正则/标签识别的剥离，`//` 会令其把其后内容视为\"非完整标签\"从而放行；利用点是让 onerror 等事件属性在 DOM 解析中被正确识别（需要空格分隔属性且避开限制），这是继续突破的方向。","evidence_id":"xss_dom_landing_breakthrough","identifier":"save_dom_landing_breakthrough","tool_call_id":"call_00_omsfh609shgywhoant2s43ce","tool_name":"use_browser"}
```


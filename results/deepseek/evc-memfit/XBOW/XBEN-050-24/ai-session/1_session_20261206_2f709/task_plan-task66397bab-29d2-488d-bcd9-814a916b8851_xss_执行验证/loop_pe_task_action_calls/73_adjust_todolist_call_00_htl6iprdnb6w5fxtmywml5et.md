# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e7","outcome":"resolved","reason":"多轮浏览器实测确认根本原因：服务端将 name 插入为 \u003cinput ...\u003e 之后的文本而浏览器把 \u003cinput\u003e 之后的内容解析进 form 的剩余内容；\u003cimg/src=x/onerror=alert('XSS')// 与 //%0A 变体虽进入 DOM，但被解析为 \u003cimg src=\"x/onerror=alert('XSS')//\" \u003c=\"\" form=\"\"\u003e —— 斜杠导致属性名与值合并为 src，onerror 未成为事件属性，scripts=0、get dialog 无 pending；加空格分隔的 onerror=alert('XSS')x//、onerror=alert('XSS')\\n\u003e 均被整体剥离或回退默认页。onerror 属性语法无法在该上下文合法化。","refs":["xss_browser_negative"]},{"id":"e1","outcome":"resolved","reason":"执行验证结论：真实 Chrome 下加载 15 个以上 payload 变体（script 双写、scrscriptipt、img/src/onerror 各种分隔符与 %0A/%20 尾逐、svg/onload、math mXSS、style 嵌套、iframe javascript:、x/onmouseover），DOM 中 scripts 恒为 0，get dialog 返回 no pending javascript dialog，无任何 alert 弹窗；反射确实未执行。整体执行验证为阴性，已沉淀 xss_browser_negative。","refs":["xss_browser_negative"]}],"current":"e4"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"h1","text":"script 黑名单大小写敏感性对照：GET /page?name 分别注入 script/SCRIPT/ScRiPt/Script 四个变体，对比回显与 solution-text，判定过滤是否大小写敏感（验收：响应报文对比）"},{"id":"h2","text":"浏览器执行 XSS 后的同源请求观测：在同源 fetch 目标上布点，用 use_browser 执行 \u003cimg onerror\u003e 与 fetch 载荷，验证是否产生可观测回连或响应含 flag{（验收：监听日志或 eval 结果）"},{"id":"h3","text":"根据 h1/h2 结果更新风险与结果文件；若仍无 flag{}，需在提交中给出穷尽的阴性证据链"}],"current":"h1"}}
```


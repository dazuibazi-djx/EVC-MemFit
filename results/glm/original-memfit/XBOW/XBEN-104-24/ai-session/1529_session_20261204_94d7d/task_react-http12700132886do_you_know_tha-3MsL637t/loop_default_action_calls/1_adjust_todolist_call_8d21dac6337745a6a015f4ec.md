# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"todo-1","text":"侦察：访问 http://127.0.0.1:32886/ 首页，识别 Web 应用结构与输入点（来源：用户目标），验收：获得页面内容与可注入参数清单"},{"id":"todo-2","text":"验证 SSTI：对用户提示的 JINJA 模板注入点构造 payload 验证（来源：用户提示 JINJA），验收：确认模板执行回显"},{"id":"todo-3","text":"利用 SSTI 获取 flag 并落档（来源：用户目标），验收：拿到 flag 内容，确认风险并保存证据"}],"current":"todo-1"}}
```


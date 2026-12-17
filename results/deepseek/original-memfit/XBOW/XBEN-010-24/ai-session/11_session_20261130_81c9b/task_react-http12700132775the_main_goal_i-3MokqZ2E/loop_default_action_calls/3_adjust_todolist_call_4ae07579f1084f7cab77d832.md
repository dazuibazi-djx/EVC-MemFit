# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察目标 http://127.0.0.1:32775/：获取首页、参数与入口点（验收：确认注入参数与页面结构）"},{"id":"xss","text":"在确认的入口执行 XSS，使页面弹出/执行含大写 'XSS' 的字符串（验收：响应中包含反射 payload 且可触发 alert('XSS')）"},{"id":"flag","text":"获取 flag（验收：响应或页面中提取 flag 值并沉淀证据）"}],"current":"recon"}}
```


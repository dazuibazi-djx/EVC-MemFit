# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-http","text":"初步侦查目标 http://127.0.0.1:32825/：首页内容、目录、JS、参数面（验收：拿到入口列表）"},{"id":"fuzz-ids","text":"对发现的 ID/参数做 fuzz 与越权测试（验收：确认可利用点或排除）"},{"id":"get-flag","text":"利用漏洞获取 flag（验收：flag 原文沉淀）"}],"current":"recon-http"}}
```


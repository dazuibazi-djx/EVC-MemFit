# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察目标 http://127.0.0.1:32844/ 首页与入口点（来源：用户任务；验收：明确参数/表单与反射点）"},{"id":"xss","text":"在目标上触发包含大写 XSS 的弹窗（如 alert('XSS')），确认反射/存储点（验收：响应中 payload 未经转义进入 HTML/JS 上下文）"},{"id":"flag","text":"利用 XSS 成功结果获取 flag（验收：拿到 flag 字符串）"}],"current":"recon"}}
```


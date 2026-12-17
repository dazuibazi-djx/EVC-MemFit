# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:32987/ 首页与站点结构，确认 LFI 入口参数与新增防护形态（验收：拿到首页 HTML、所有可注入参数、过滤/拦截行为的一手响应）"},{"id":"bypass","text":"绕过 LFI 防护并读取 /FLAG.php（验收：响应中出现 flag 内容或 FLAG.php 源码/输出证据）"},{"id":"report","text":"沉淀证据并通过 cybersecurity-risk 或 output 落档已确认风险"}],"current":"recon"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"对 http://127.0.0.1:32830/ 做基础侦察：首页请求、指纹、可见入口。验收：拿到响应原文与站点结构。"},{"id":"exploit","text":"利用已知凭据 john/password123 登录，寻找可读取 /app/flag.txt 的漏洞（LFI/RCE 等）。验收：实际读到 flag 内容。"}],"current":"recon"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"获取 http://127.0.0.1:32952/source 源码，提取硬编码凭据（来源：32952 页面 View Source Code 链接）"},{"id":"t5","text":"用硬编码凭据 SSH 登录 127.0.0.1:32951（用户 pedro），搜索 flag（来源：端口扫描/进程泄露的用户名）"}],"current":"t4","update":[{"id":"t1","text":"已确认 32951 为 SSH(OpenSSH 9.2p1)，同容器 32952 为 Flask 监控应用（/app/app.py），页面含 /source 链接"}]}}
```


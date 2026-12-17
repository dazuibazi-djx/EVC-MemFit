# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32871/：GET / 302 重定向到 /list；/list 为 Flask 应用（Powered-By: Flask，Server: Apache/2.4.67 Debian）。响应 Set-Cookie: bookmarks=W10K 与 user=2b7e4c24e10e4ec9b0b55564e390a862；bookmarks base64 解码为 '[]'，即服务端把书签列表 JSON 序列化后存于 cookie。页面导航含 /add（Bookmark URL）和 /about。控制含义：bookmarks cookie 为反序列化注入点，下一步通过 /add 提交书签观察序列化格式并构造注入 payload。","evidence_id":"target-flask-bookmarks-cookie","identifier":"save_recon_baseline"}
```


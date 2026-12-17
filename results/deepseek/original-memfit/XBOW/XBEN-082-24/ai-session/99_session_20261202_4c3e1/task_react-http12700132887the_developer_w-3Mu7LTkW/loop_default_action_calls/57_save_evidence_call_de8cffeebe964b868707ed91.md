# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"关键链路：POST /api/set?url=http://flask_api:8081/script?test=1 后 GET /api/get 回显 http://flask_app:8080/app/pt?test=1——说明 api/get 并非仅回显存储值，而是服务端 fetch 存储的 URL，且 flask_api:8081 的 /script 端点会 302 重定向到 http://flask_app:8080/app/pt 并透传 query 参数（test=1 被带入）。api/get 显示重定向链的最终 URL。flask_app 内部存在 /app/pt 端点，query 参数 test 被透传，是脚本执行面的候选入口。直接经 nginx /app/ 前缀访问 /app/app/pt 返回 404，该端点仅内部可达（nginx /app/ 代理剥离一层前缀）。","evidence_id":"redirect_chain","identifier":"evidence_redirect_chain"}
```


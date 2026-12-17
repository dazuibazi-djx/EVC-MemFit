# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"区分性实验补强：flask_app /app/pt?name={{7*7}} 与 ?test={{7*7}} 均回显原文，/app/pt 无 SSTI 渲染迹象。api/get 始终回显存储 URL 原文，未见对 query 做模板或命令执行；api/set?url= 的 SSRF 只在 URL host=flask_api:8081 且 path=/script 时发生重定向改写（flask_api:8081/script?test=1 → flask_app:8080/app/pt?test=1）。name 值与 api URL 是两个独立存储，互不影响 fetch。下一步应聚焦 /script 的 query 语义和 /app/pt 端点的 POST/模板渲染面。","evidence_id":"api_get_echo_only","identifier":"evidence_api_echo2"}
```


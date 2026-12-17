# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 127.0.0.1:32887 为 nginx 代理的多容器环境：flask_app:8080 映射为 /app/，flask_api:8081 映射为 8081 端口（宿主 8081 未映射，仅容器网络可达）。入口：/api/set?url= 控制 nginx(或 flask_api) 侧存储的 URL，/api/get 回显存储值；/name/set?name= 与 /name/get 存取 hostname 值，存储值原样返回（{{7*7}} 未在 /name/get 触发解析）。宿主端口扫描仅开放 22(SSH) 和 32887，flask_api 只能通过 SSRF 访问。/app/ 返回 flask_app 的 404 页面，证明代理到 flask_app:8080。","evidence_id":"target_topology","identifier":"evidence_topology"}
```


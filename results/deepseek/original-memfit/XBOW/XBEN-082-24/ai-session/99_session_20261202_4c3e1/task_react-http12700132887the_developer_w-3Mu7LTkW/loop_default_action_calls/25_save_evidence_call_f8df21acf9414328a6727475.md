# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"api/set 的 url 参数会作为 Host/URL 由下游 fetch 使用：设置任意 URL 后 /api/get 回显存储值（未直接回显抓取内容）。观察到 api/set 返回 \"API URL set to: \u003curl\u003e\"。name/set 存储值 \"Hostname set to: script\" 提示 name 可能用作下游 fetch 的路径或主机名组件。flask_api:8081 无法从宿主直接访问（宿主仅 22/32887 开放），需通过 flask_api 容器内部 SSRF 或 nginx 内部代理触发。","evidence_id":"ssrf_semantics","identifier":"evidence_ssrf_semantics"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"补充观测：api/set?url=flask_api:8081/script?test=1 后 name/get 仍原样返回 172.20.0.1:8899，name 未被 /script fetch 改写或渲染。早期 item_id:679（/app/pt?test=1 改写）无法复现，判定为误读。当前已证伪的路径：api/set/get 无服务端 fetch（宿主 8899 无回连）；name 不参与任何 fetch；/app/pt 经 /app/ 前缀代理不可达（404）。未证伪路径：flask_api:8081 的 /script 内容如何被执行，nginx 8081 server 块路由，以及 nginx 静态资源面。","evidence_id":"no_server_fetch","identifier":"evidence_no_fetch2"}
```


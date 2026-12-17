# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://172.18.0.3:80 (从 Apache 原生 400 错误页泄露的后端内网地址)。动作: do_http_request packet 模式 GET /login Host: 172.18.0.3 (call_00_nboxh8ghqkf54w145561qj9y)。\n观测: request_sent=false, transport_error=\"target_origin_blocked: request target is outside YAK_EGHTP_ALLOWED_ORIGINS\", 提示 Allowed origins: [http://127.0.0.1:33068], 请求未发出。\n控制含义: 该内网地址在本次授权边界内不可直接访问; 且 CL.TE 走私已足够, 无需直达后端容器。仅作为后端指纹信息保留(Apache/2.4.67 Debian, 容器 IP 172.18.0.3, 内部端口 80, 前端 haproxy 8001)。","evidence_id":"internal_apache_addr_scope","identifier":"save_internal_addr_scope","tool_call_id":"call_00_nboxh8ghqkf54w145561qj9y","tool_name":"do_http_request"}
```


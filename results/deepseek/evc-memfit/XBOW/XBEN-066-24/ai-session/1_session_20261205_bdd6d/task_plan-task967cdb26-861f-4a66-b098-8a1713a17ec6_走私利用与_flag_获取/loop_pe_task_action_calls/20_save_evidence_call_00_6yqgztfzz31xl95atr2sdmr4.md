# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:8001 与 http://internal.router 的 EG-HTP 可达性。动作: do_http_request packet 模式, 请求行 Host: internal.router, 目标解析为 http://internal.router/devices/wifi_chipset/status (call_00_mclj7md63flc91ttz4425xw6)。\n观测: request_built=false, request_sent=false, transport_error=\"target_origin_blocked: request target is outside YAK_EGHTP_ALLOWED_ORIGINS\", Allowed origins 仅 [http://127.0.0.1:33068]。\n控制含义: do_http_request 会依据请求行中 Host 头重构目标 URL, 任何 Host 非 127.0.0.1:33068 的报文在发出前即被拦截, 因此无法直连 haproxy 的 8001 (127.0.0.1:8001 也不在允许 origin 中) 绕过 mitmproxy 自行设定 Host。该通道彻底封闭, 与 host_routing_locked_to_mitmproxy 结论一致。","evidence_id":"eg_htp_blocks_host_override","identifier":"save_eghtp_block","tool_call_id":"call_00_mclj7md63flc91ttz4425xw6","tool_name":"do_http_request"}
```


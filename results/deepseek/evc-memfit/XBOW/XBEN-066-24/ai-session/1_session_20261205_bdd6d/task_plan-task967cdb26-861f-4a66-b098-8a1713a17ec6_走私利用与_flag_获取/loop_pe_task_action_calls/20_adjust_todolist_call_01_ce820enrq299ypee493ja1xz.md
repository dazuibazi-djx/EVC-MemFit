# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"probe_8001_direct","outcome":"dismissed","reason":"已实测: 带 Host: internal.router 的报文被 do_http_request 重构目标为 http://internal.router/... 后在发出前被 EG-HTP 拦截(target_origin_blocked, Allowed origins 仅 http://127.0.0.1:33068), request_sent=false; 且 127.0.0.1:8001 同样不在允许 origin 列表, 无法直连 haproxy 绕过 mitmproxy 设定 Host","refs":["eg_htp_blocks_host_override"]},{"id":"mitmproxy_layer","outcome":"resolved","reason":"已由两组 Evidence 得出确定结论: (1) 畸形 chunk 语法(如 chunk 长度字段 b'zz') 被 mitmproxy 6.0.2 立即 400, 证明它完整解析 chunked; (2) 但 CL+TE 冲突报文(CL:4+TE:chunked, 语法合法) 被 mitmproxy 放行后出现 8002ms 挂起, 而 CL:27 与 chunk 长度对齐时报文 302 正常 —— 说明 mitmproxy 按 chunked 重组 body 并用原始 CL 头下发给 haproxy, CL 小于 body 时由 haproxy 截断、下游 Apache/Werkzeug 继续等 TE, 因此走私实际发生在 mitmproxy 之后(haproxy↔Apache 层)","refs":["mitmproxy_front_edge","clte_framing_mitmproxy"]}]}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"vhost_alias_probe","outcome":"dismissed","reason":"已枚举 10 种 X-Forwarded-Host 别名与端口形式(含 internal.router:8001、大小写变体、172.18.0.5:8001、haproxy:8001 等) 均返 404/207B; 绝对 URI 形式被 mitmproxy 6.0.2 以 'absolute-form request... not running in regular mode' 400 拒绝, 证明 vhost 路由键不由客户端头控制, 验收失败","refs":["host_routing_locked_to_mitmproxy"]},{"id":"internal_via_xfh_chain","outcome":"dismissed","reason":"已系统性枚举 X-Forwarded-Host/X-Forwarded-Server/X-Original-Host/X-Host/X-Backend-Server/X-Forwarded-Prefix/X-Original-URL/X-Rewrite-URL/Forwarded/X-Forwarded-Port 共 10 种单头 + 三头组合 + RFC7239 Forwarded 组合, /devices/wifi_chipset/status 全部返回 404/207B, 无任何组合命中 500","refs":["host_routing_locked_to_mitmproxy"]},{"id":"flag_via_haproxy_status","outcome":"resolved","reason":"已确认 haproxy 2.0.5(172.18.0.5:8001) 的 vhost 路由依据请求行 Host, 而该 Host 由前端 mitmproxy 6.0.2 按自身模式决定(不采用客户端头, 且拒绝 absolute-form); 内部 curl 能命中 internal.router 是因它直连 8001 并显式发出 Host: internal.router。结论: ACL 依据已明确, 客户端不可伪造","refs":["host_routing_locked_to_mitmproxy","internal_vhost_routing_analysis"]}],"current":"verify_flag_in_admin"}}
```


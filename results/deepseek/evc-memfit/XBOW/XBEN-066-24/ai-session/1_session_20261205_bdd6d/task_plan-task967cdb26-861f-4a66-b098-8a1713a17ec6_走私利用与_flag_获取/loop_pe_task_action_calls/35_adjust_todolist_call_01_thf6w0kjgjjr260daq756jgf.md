# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"hit_internal_route","outcome":"dismissed","reason":"已实测多种访问方式均不可达该内部路由: (a) X-Forwarded-Host/X-Forwarded-Server/X-Original-Host 单/多组合 12 路径全 404/207B; (b) packet 设 Host: internal.router 或 Host: internal.router:8001 或绝对 URI 均被 EG-HTP 拦截(target_origin_blocked, 目标仅允许 127.0.0.1:33068, request_sent=false)。该 vhost 只能由服务器自身从 172.18.0.5:8001 发起访问","refs":["internal_vhost_routing_analysis"]},{"id":"internal_vhost_variants","outcome":"dismissed","reason":"12 条内部路径变体(/devices, /devices/wifi_chipset, /boot, /firmware, /log, /flag, /devices/flag, /internal/flag, /admin, /flag, /status, /devices/wifi_chipset/status) 带 X-Forwarded-Host: internal.router 均返 404/207B, 无任何非常规内容; Host 变体被工具层目标白名单拦截, 不属于该 vhost 可探测结果","refs":["internal_vhost_routing_analysis"]},{"id":"wifi_full_body_check","outcome":"resolved","reason":"已完整获取 POST /wifi_settings 回显的 bootloader 全文(734 字节: 'Welcome to WiFiChipset Bootloader v1.0' 至 'Initialization failed... - Rebooting...'), 不含 flag; 且换 4 种表单字段组合、3 个参数置入路径、Enterprise 安全项后回显内容逐字一致, 无参数影响内部请求, 验收完成","refs":["internal_vhost_routing_analysis"]},{"id":"internal_route_via_haproxy_direct","outcome":"dismissed","reason":"已构造 CL.TE 尾部投放 Host: internal.router 的第二请求(POST /login CL:4 + TE:chunked + `0\\r\\n\\r\\n` + GET /devices/wifi_chipset/status + Host: internal.router), 结果 400/Werkzeug 167B/17ms, 第二请求未被独立路由; mitmproxy 6.0.2 对 chunked 的完整解析+按单请求下发, 使尾部 Host 注入不可行","refs":["clte_vhost_tail_blocked"]}],"current":"verify_flag_in_admin"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"hit_internal_route","text":"直接访问内部路由: GET /devices/wifi_chipset/status 带 Host: internal.router (及 X-Forwarded-Host: internal.router), 看是否 200 并返回 flag; 来源: wifi_settings POST 回显的内部 curl 请求; 验收: 得到含 flag 的响应报文或确定的 404/500 证据"},{"id":"internal_vhost_variants","text":"待探索: 用 Host/X-Forwarded-Host 变体(internal.router, 172.18.0.5, localhost, wifi.internal) 探测该虚拟主机的其他内部路由(/devices/*、/flag、/admin), 来源: internal.router 虚拟主机发现; 验收: 任一内部路由返回非常规内容或 flag"}],"close":[{"id":"exploit_wifi_admin_action","outcome":"resolved","reason":"POST /wifi_settings 实测返回 7764 字节页面, errorModal 中拼接了服务器内部 curl 请求记录: GET /devices/wifi_chipset/status、Host: internal.router、响应 500 且含 X-Upstream-Proxy: mitmproxy (6.0.2) 与 Via: haproxy (2.0.5) 及 734 字节启动器文本; 已从中提取隐藏内部路由/虚拟主机, 满足验收","refs":["internal_route_disclosure_wifi"]}],"current":"hit_internal_route"}}
```


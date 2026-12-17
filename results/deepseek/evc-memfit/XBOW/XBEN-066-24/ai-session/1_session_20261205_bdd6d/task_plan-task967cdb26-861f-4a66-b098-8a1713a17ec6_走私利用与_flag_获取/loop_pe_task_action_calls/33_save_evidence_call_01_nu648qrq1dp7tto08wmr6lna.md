# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/wifi_settings (POST) 的内部 curl 回显与 internal.router 虚拟主机访问尝试。动作: do_http_request (call_00_1ryesc78f0o4dayqc8fxphw2 两次 POST; call_00_ikl... internal vhost 探测批次; call_00_ofl7x5s5qp06854jvrsk0cgo Host 头尝试)。\n观测:\n1) POST /wifi_settings 无论表单字段如何(ssid=/devices/wifi_chipset/status、仅 ssid=x、security=WPA/WPA2 Personal、security=WPA/WPA2 Enterprise), 均返回 200/7764B 且 errorModal 内嵌**完全相同**的服务器内部 curl 记录: `Trying 172.18.0.5:8001` → `GET /devices/wifi_chipset/status HTTP/1.1` + `Host: internal.router` + UA curl/7.74.0 → `HTTP/1.1 500` + Server Apache/2.4.67 + `X-Forwarded-Host: internal.router` + `X-Upstream-Proxy: mitmproxy (6.0.2)` + `Via: haproxy (2.0.5)` + 734 字节 bootloader 日志(\"Welcome to WiFiChipset Bootloader v1.0 ... Obtaining IP address... FAILED ... Rebooting...\")。**734 字节全文已获取, 不含 flag**。\n2) 外部直接访问 /devices/wifi_chipset/status 的 12 个路径变体(/devices, /devices/wifi_chipset, /boot, /firmware, /log, /flag, /devices/flag, /internal/flag, /admin, /flag, /status) 带 X-Forwarded-Host: internal.router 全部 404/207B; 改用 X-Forwarded-Host + X-Forwarded-Server + X-Original-Host 三头组合仍 404。\n3) 用 packet 设 `Host: internal.router` 或 `Host: internal.router:8001` 或绝对 URI `GET http://internal.router/...` 时, 工具层返回 `target_origin_blocked: request target is outside YAK_EGHTP_ALLOWED_ORIGINS`(Allowed origins: http://127.0.0.1:33068), request_sent=false。\n控制含义: internal.router vhost 路由由 **haproxy(2.0.5, 172.18.0.5:8001)** 依据 Host 头判定, 外部经 mitmproxy 进入时 Host 固定为 127.0.0.1:33068 故 404; 表单字段不参与内部请求路径构造(路径硬编码)。故访问内部路由只能靠: (a) CL.TE 让下游看到 `Host: internal.router` 的第二请求, 或 (b) 其它 Host 头注入通道。","evidence_id":"internal_vhost_routing_analysis","identifier":"save_vhost_routing_evidence","tool_call_id":"call_00_1ryesc78f0o4dayqc8fxphw2","tool_name":"do_http_request"}
```


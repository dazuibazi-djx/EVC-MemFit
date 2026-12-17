# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/devices/wifi_chipset/status (internal.router vhost) 与 mitmproxy 6.0.2 前端的请求形态处理。动作: do_http_request (call_01_h6yu3jbvctpraffnoun3gtrk 批次, 含 10 个 X-Forwarded-Host 别名 + 1 个绝对 URI 形态)。\n观测:\n1) X-Forwarded-Host 取值 internal.router、internal.router:8001、internal.router:33068、internal.router.:8001、Internal.Router、INTERNAL.ROUTER、internal.router.、172.18.0.5:8001、172.18.0.5、localhost:8001、haproxy:8001 共 10 种 → 全部 404/207B(Werkzeug 模板), 无一返回 500。\n2) 绝对形式请求行 `GET http://127.0.0.1:33068/devices/wifi_chipset/status HTTP/1.1` + `Host: internal.router` → **400 Bad Request, `Server: mitmproxy 6.0.2`, 423 字节**, 正文 `HttpException('Mitmproxy received an absolute-form request even though it is not running in regular mode. This usually indicates a misconfiguration, please see the mitmproxy mode documentation for details.')`。\n控制含义: (1) mitmproxy 6.0.2 以**反向代理(非 regular)模式**运行, 拒绝绝对形式请求, 说明 Host 头在 mitmproxy 层就被用于上游选择, 外部无法借绝对 URI 改变上游; (2) 所有 host 转发的头变体无一被后端用作 vhost 选择键, 证明 internal.router 的路由只认请求行中的 Host 由 mitmproxy 依据其配置(监听端口/SNI)决定, 而非客户端提供的头; (3) 因此经由 33068 端口的外部路径无法访问 internal.router vhost, 内部路由只能由应用自身从 172.18.0.5:8001 发起。","evidence_id":"host_routing_locked_to_mitmproxy","identifier":"save_host_routing_locked","tool_call_id":"call_01_h6yu3jbvctpraffnoun3gtrk","tool_name":"do_http_request"}
```


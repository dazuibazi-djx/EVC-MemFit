# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## CL.TE/TE.CL 请求走私确认\n\n### CL.TE 走私 (Frontend HAProxy 按 CL, Backend mitmproxy 按 TE)\n- **Variant 1** (smuggle GET /devices/wifi_chipset/status Host:internal.router): 3 responses from 2 requests → 405(POST /) + 404(走私GET /devices/wifi_chipset/status) + 200(跟随GET /login). 走私确认.\n- **Variant 2** (smuggle GET /flag): 同样 3 responses → 405 + 404 + 200. 走私确认.\n- **Desync Two** (smuggle 2 requests /dashboard + /wifi_settings): 4 responses → 405 + 200(3170) + 200(3170) + 200(3090). 走私确认.\n- **Post /wifi_settings (correct cookie)**: 3 responses but middle returned \"Invalid username\" page (3170 bytes), 非 /wifi_settings 正常响应. Content-Length mismatch (declared 20, actual body 23 chars) 导致 Flask 误解析.\n\n### TE.CL 走私\n- **Variant 1** (chunk body + CL=5): 仅 2 responses (405 + 200) → 走私未生效, mitmproxy 吞掉了多余数据.\n- **Variant 2** (TE:chunked + CL=0, empty chunk + smuggled after terminator): 3 responses → 405 + 404 + 200. 走私确认.\n\n### 失败变体\n- **TE Obfuscation** (space before colon in TE header): HAProxy 返回 400 \"Your browser sent an invalid request\" → HAProxy 拒绝非标准 TE 格式.\n- **HTTP/1.0 外层**: 仅 1 response (405 + Connection: close) → HTTP/1.0 关闭连接, 走私请求无法留在 buffer.\n- **Dual TE headers**: 超时未完成.\n\n### 关键架构发现 (负面)\n- 走私请求被 mitmproxy 接收后直接转发至 Flask 后端, **不经过 HAProxy 的 Host-based 路由**. 因此 smuggled request 中设置 `Host: internal.router` 无法触发 HAProxy 将请求路由至内部服务 (172.18.0.5:8001).\n- 内部路径 /devices/wifi_chipset/status 仅在 Flask 应用代码内部通过 HTTP 请求调用 HAProxy 时可达 (POST /wifi_settings 触发的 server-side 请求), 外部走私无法到达.\n- 走私确认 desync 存在, 但需结合缓存投毒 (task 1-5) 或寻找其他可利用的内部路径才能获取 flag.","identifier":"smuggling_confirmed_evidence","next_movements":[{"id":"clte_tecl_smuggling","op":"done"}]}
```


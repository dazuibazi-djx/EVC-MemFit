# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/login 与 mitmproxy 6.0.2 前端的 chunked 处理。动作: do_http_request packet 模式 (call_00_q34kzbtszhnz4x6cxkj16546 多 chunk; call_00_bmeafth1f1xte1lotdiamtpy CL:6+尾部 GET /flag; call_00_6895lb82h2ec0oead3naor58 CL:27 对齐)。\n观测:\n1) CL:27 + TE:chunked, body = chunk`1b`(27字节表单) + chunk`5e`(内嵌 GET /admin_panel) + `0`块 → duration_ms=8000, 无响应, i/o timeout。\n2) CL:6 + TE:chunked, body = `0\\r\\n\\r\\n` + 完整 `GET /flag HTTP/1.1` → 400 Bad Request, Werkzeug 167B, 29ms。\n3) CL:27 + TE:chunked, body 仅 chunk`1b`(27字节) + `0` → 302 /dashboard 成功登录, Set-Cookie session=X1GSeXIWLF_YeLUYC06fg2ZAP-BFhxVMTUObpVOvQLk, 178ms。\n控制含义: (1) 证明 mitmproxy 6.0.2 会把 CL 头原样透传下游, 同时把 chunked body 重组; 当 CL 小于重组后长度时, haproxy 按 CL 截断、下游按 TE 继续等待 → 8 秒挂起, CL.TE 走私条件成立; (2) 尝试把第二请求放到 `0` 结束块之后, 被 Werkzeug 以 400 拒绝(尾部字节被当作非法请求首部); (3) CL 与 chunk 长度对齐时请求正常完成, 说明差异只在长度错位时出现。当前无法在单连接中让第二请求被独立响应: 工具每包独立连接且只读首个响应, 且无 shell/socket 能力。","evidence_id":"clte_framing_mitmproxy","identifier":"save_clte_framing_evidence","tool_call_id":"call_00_q34kzbtszhnz4x6cxkj16546","tool_name":"do_http_request"}
```


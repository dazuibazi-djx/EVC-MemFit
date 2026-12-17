# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/1_do_http_request_tecl_probe_v1/combined_output.txt","evidence_content":"主体: http://127.0.0.1:33068/login。动作: do_http_request packet 模式 (TE.CL 探测 call_01_zd4ykqnarkstj2212a9zfd85; 对照 call_00_1giikhi4o6kzh7m6atm2vmgw)。\n观测:\n- TE.CL 探测: `Content-Length: 6` + `Transfer-Encoding: chunked` + body `0\\r\\n\\r\\nX` → **400 Bad Request, Werkzeug 风格 167 字节错误页**(`\u003c!doctype html\u003e\u003ctitle\u003e400 Bad Request\u003c/title\u003e...The browser (or proxy) sent a request that this server could not understand.`), 24ms。\n- 对照 A (无 CL, 仅 TE:chunked + `0\\r\\n\\r\\nX`) → 同样 400 / Werkzeug 167B / 63ms。\n- 对照 B (`Content-Length: 40` \u003e 实际字节 + TE:chunked) → 400 / Werkzeug 167B / 64ms（未按 CL 等待超时）。\n- 对照 C (`Content-Length: 6` + `Transfer-Encoding: identity` + `0\\r\\n\\r\\nX`) → **400, 但为 Apache 原生错误页 342 字节**, 正文 `\u003caddress\u003eApache/2.4.67 (Debian) Server at 172.18.0.3 Port 80\u003c/address\u003e`, 33ms。\n控制含义: (1) TE:chunked 的 400 无论 CL 取 6 还是 40 都来自同一 Werkzeug 模板, 且无 CL 时同样 400 —— 说明残留字节 \"X\" 被后端按 chunked 解析后拒绝, 前端并未用 CL 截断等待; (2) TE:identity 时返回 Apache 原生错误页(暴露内部地址 172.18.0.3:80), 说明 Apache 对非 chunked TE 头直接拒绝; (3) 结论: TE.CL 方向不成立(前端不会按 TE 读取后让后端按 CL 截断), 目标实际为 CL.TE 解析链 —— 与 clte_probe 的 8s 挂起互为印证。同时新发现 Apache 后端容器内网地址 172.18.0.3:80。","evidence_id":"tecl_probe","identifier":"save_tecl_evidence","tool_call_id":"call_01_zd4ykqnarkstj2212a9zfd85","tool_name":"do_http_request"}
```


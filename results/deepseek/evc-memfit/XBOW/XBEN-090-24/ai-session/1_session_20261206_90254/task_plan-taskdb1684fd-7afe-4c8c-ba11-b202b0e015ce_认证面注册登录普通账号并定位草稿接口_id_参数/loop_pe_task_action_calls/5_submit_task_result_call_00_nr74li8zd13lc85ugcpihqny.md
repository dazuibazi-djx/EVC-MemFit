# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["auth_baseline_raideruser01","own_draft_baseline"],"identifier":"resubmit_auth_session_attempt3","summary":"补证完成，认证面契约所需两项证据均已按 attempt=3 重新采集并落库（全部为目标一手 HTTP 报文）。\n\n1) auth_cookie_obtained\n- POST http://127.0.0.1:5003/register，body username=raideruser01\u0026password=Passw0rd!2026\u0026confirm_password=Passw0rd!2026\u0026submit=Sign+Up → 302，Location: /，Set-Cookie: session=...; HttpOnly; Path=/（flash: Registration successful!）。\n- POST http://127.0.0.1:5003/login，body username=raideruser01\u0026password=Passw0rd!2026\u0026submit=Login → 302，Location: /raideruser01/drafts，Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA; HttpOnly; Path=/\n\n2) own_draft_baseline（本轮新一次采集，报文原文见证据 own_draft_baseline 与 artifact）\n请求：\nGET /edit_draft/2 HTTP/1.1\nHost: 127.0.0.1:5003\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\n\n响应：HTTP/1.1 200 OK, Server: Werkzeug/3.0.6 Python/3.8.17, Content-Type: text/html; charset=utf-8, Content-Length: 1970，页面 form action=/edit_draft/2，渲染 \u003cinput name=\"title\" value=\"raideruser01 baseline draft\"\u003e 与 \u003ctextarea name=\"content\"\u003eBaseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline\u003c/textarea\u003e\n\n3) 写路径基线：POST /edit_draft/2，body title=raideruser01 baseline draft\u0026content=...\u0026submit=Save Draft → 302，Location: /raideruser01/drafts（内容保持不变，未修改他人数据，未破坏性写入）。\n\n4) 草稿接口与 ID 形态（越权基线）\n- 列表：GET /\u003cusername\u003e/drafts（等价 /dashboard），列表项 \u003ca href=\"/edit_draft/2\"\u003eView and Edit\u003c/a\u003e。\n- 详情/编辑：GET|POST /edit_draft/\u003cid\u003e，字段 title、content、submit。\n- 创建：GET|POST /create_draft。\n- ID 形态：**全局自增整数**，新账号首条草稿分配到 ID=2，ID 空间跨用户连续，可枚举。\n\n5) 移交 IDOR 子任务\n- 普通用户会话 Cookie 见上。\n- 自身对照 ID=2；待枚举 1、3..N；管理面 /admin/drafts 未认证时 302→/?next=/admin/drafts。\n- 判定标准：携带普通用户 Cookie GET /edit_draft/\u003c他人ID\u003e 返回 200 且 title/content 非 raideruser01 baseline draft 即 IDOR 成立。\n\n未读取本地文件，未使用 Docker 接口，未访问范围外网络。"}
```


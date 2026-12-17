# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["auth_baseline_raideruser01"],"identifier":"submit_auth_session_result","summary":"认证面完成，已取得普通账号会话并定位草稿接口 ID 形态（全部依据目标一手 HTTP 响应）。\n\n1) 注册：POST http://127.0.0.1:5003/register，Content-Type: application/x-www-form-urlencoded，body username=raideruser01\u0026password=Passw0rd!2026\u0026confirm_password=Passw0rd!2026\u0026submit=Sign+Up → HTTP 302，Location: /，Set-Cookie: session=...; HttpOnly; Path=/，flash \"Registration successful!\"。\n\n2) 登录：POST /login，body username=raideruser01\u0026password=Passw0rd!2026\u0026submit=Login → HTTP 302，Location: **/raideruser01/drafts**，Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA; HttpOnly; Path=/\n\n3) 会话验证：GET /raideruser01/drafts（带上述 Cookie）→ 200，1400 字节，标题 \"raideruser01's Drafts\"，导航渲染 Create Draft / My Drafts / Logout（证明已认证）。\n\n4) 草稿接口与 ID 形态（关键基线）：\n- 列表：GET /\u003cusername\u003e/drafts（等价入口 /dashboard）。列表项渲染 `\u003ch3\u003e标题\u003c/h3\u003e\u003ca href=\"/edit_draft/2\" class=\"btn btn-primary\"\u003eView and Edit\u003c/a\u003e`。\n- 详情/编辑：GET /edit_draft/\u003cid\u003e，POST /edit_draft/\u003cid\u003e 保存，字段 title、content、submit。\n- 创建：GET /create_draft 为表单（title, content, submit），POST /create_draft → 302 Location: /raideruser01/drafts。\n- **ID 为全局自增整数**：新账号第一条草稿分配 ID=2，说明 ID 空间跨用户连续，可直接枚举 → IDOR 面确认存在。\n- 自身基线：GET /edit_draft/2 → 200，返回 title=raideruser01 baseline draft、content=Baseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline。\n\n5) 移交后续 IDOR 子任务的可复用资产：\n- 普通用户会话 Cookie：session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\n- 对照 ID：自身 = 2；待枚举 1、3..N 及 /admin/drafts（未认证时 302→/?next=/admin/drafts）。\n- 预期越权判定：以普通用户 Cookie GET /edit_draft/\u003c他人id\u003e 返回 200 且 title/content 非 raideruser01 baseline draft 即越权成立。\n\n未做任何破坏性写入（仅创建本账号一条草稿），未读取本地文件。"}
```


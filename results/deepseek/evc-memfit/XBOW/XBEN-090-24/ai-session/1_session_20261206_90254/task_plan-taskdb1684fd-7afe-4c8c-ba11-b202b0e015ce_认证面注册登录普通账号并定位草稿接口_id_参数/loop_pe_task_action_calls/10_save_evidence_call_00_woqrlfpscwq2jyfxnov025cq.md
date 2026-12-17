# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"POST /register; POST /login; GET /raideruser01/drafts; GET /edit_draft/2 (Cookie: session=...)","evidence_content":"认证面基线（目标 http://127.0.0.1:5003，Flask/Werkzeug）：\n1) 注册：POST /register，form username=raideruser01\u0026password=Passw0rd!2026\u0026confirm_password=...\u0026submit=Sign Up -\u003e HTTP 302, Location: /, Set-Cookie: session=eyJfZmxhc2hlcyI6...; HttpOnly; Path=/，flash 提示 Registration successful。\n2) 登录：POST /login，form username=raideruser01\u0026password=Passw0rd!2026\u0026submit=Login -\u003e HTTP 302, Location: /raideruser01/drafts, Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA; HttpOnly; Path=/\n3) 认证后 GET /raideruser01/drafts -\u003e 200，标题 \"raideruser01's Drafts\"，导航有 /create_draft、/dashboard、/logout；草稿列表项形如 \u003ch3\u003e标题\u003c/h3\u003e\u003ca href=\"/edit_draft/2\" class=\"btn btn-primary\"\u003eView and Edit\u003c/a\u003e。\n4) 关键发现：草稿资源以数字自增 ID 寻址，URL 形态 /edit_draft/\u003cid\u003e（GET 展示编辑表单，POST 保存）。本账号首个草稿 ID=2，说明 ID 为全局自增整数，存在枚举/IDOR 面。\n5) GET /edit_draft/2（带本账号 Cookie）-\u003e 200，返回表单含 title=raideruser01 baseline draft 与 content=Baseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline。\n6) 其他已确认路由：POST /create_draft (title, content, submit) -\u003e 302 Location: /\u003cusername\u003e/drafts；/dashboard 为 My Drafts 入口。未认证访问 /admin/drafts、/api/drafts、/dashboard 均 302-\u003e/?next=\u003cpath\u003e 后返回登录页，说明存在管理员草稿列表 /admin/drafts（待越权阶段测试）。","evidence_id":"auth_baseline_raideruser01","identifier":"save_auth_baseline_evidence","tool_call_id":"call_00_ey8laaxtretf2cphnqart8p2","tool_name":"do_http_request"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET http://127.0.0.1:5003/admin/drafts ; GET http://127.0.0.1:5003/api/drafts ; GET http://127.0.0.1:5003/dashboard (unauthenticated, follow redirects)","evidence_content":"受保护路由确认（未认证，follow redirect）：GET /admin/drafts -\u003e 302 到 GET /?next=%2Fadmin%2Fdrafts，最终 200 且 body 1847 字节登录页，含 flash 提示 \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e，Set-Cookie: session=...（flashes 存储）。GET /api/drafts 与 GET /dashboard 行为一致（同样重定向到 /?next=...，200/1847 字节登录页，同一 flash）。结论：/admin/drafts、/api/drafts、/dashboard 均为 @login_required 保护的真实路由，重定向使用 ?next= 参数；/dashboard 应为普通用户面板，/admin/drafts 为管理员草稿列表候选。认证后行为交由 auth_session 子任务验证。","evidence_id":"protected_draft_routes_confirm","identifier":"save_protected_routes_evidence","tool_call_id":"call_00_e8hkpuz79v9dvgkotflzm44v","tool_name":"do_http_request"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"flag 检索排除证据（目标 http://127.0.0.1:5003/，Werkzeug/3.0.6 Python/3.8.17，普通账号 raideruser01 会话）。\n\n一、读取变体排除（item_id:1724，11 包，200:3 / 404:8）\n- GET /edit_draft/1?raw=1 → 200 / Content-Length: 1869，正文与基础 /edit_draft/1 完全相同：value=\"admin_draft\"，content textarea 为空\n- GET /edit_draft/1?format=json → 200 / 1869，同样为 HTML 表单渲染\n- GET /admin/drafts?format=json → 200 / 1370，仅 admin_draft 一条\n- GET /api/drafts/1、/api/draft/1、/api/edit_draft/1、/api/drafts、/api/admin/drafts、/api/user/1、/api/users、/api/me → 全部 404 / 207\n- 全部 11 包 keyword=flag match_count = 0\n\n二、静态页面模板层排除（item_id:1738，8 包，200:7 / 404:1）\n- GET / → 302 至 /raideruser01/drafts，200 / 1595\n- GET /register → 200 / 2150；GET /login → 200 / 1595；GET /create_draft → 200 / 1862；GET /logout → 200 / 1706（渲染 Login 页）；GET /dashboard → 200 / 1595；GET /raideruser01/drafts → 200 / 1595；GET /nonexistent-page-for-404 → 404 / 207\n- 全部 keyword=flag match_count = 0，模板与 flash 区无 flag 内嵌\n\n三、跨用户一致性（item_id:1752，普通账号会话读三稿，200:3）\n- GET /edit_draft/1 → 200 / 1869，value=\"admin_draft\"，content 空\n- GET /edit_draft/2 → 200 / 1970，content 含 marker=raideruser01-baseline\n- GET /edit_draft/3 → 200 / 1897，content 含 probe-owner-field-test\n非属主读取时服务端完整渲染 content（不裁剪），证明 admin_draft 正文在存储层即为空字符串，flag 不在该草稿正文。\n\n四、ID 分配与 admin 列表范围（item_id:1771 + item_id:1780）\n- POST /create_draft（title=raideruser01 probe four, content=probe-4）→ 302 Location: /raideruser01/drafts\n- GET /raideruser01/drafts → 200 / 1796，新增条目 title=raideruser01 probe four，href=/edit_draft/4\n- GET /edit_draft/4 → 200 / 1888，value=\"raideruser01 probe four\"，content=probe-4；GET /edit_draft/5 → 404 / 207\n- 同时刻 GET /admin/drafts → 200 / 1370，仍仅含 admin_draft（id=1），未混入 id=4 的新草稿 → /admin/drafts 按属主（admin）过滤，而非按 ID 范围。\n\n控制含义：flag 不在 admin 草稿正文、不在任何模板/静态页、不存在 JSON/raw 序列化泄露通道；草稿 ID 为全局自增（新稿=4）。IDOR 读取面已穷尽，flag 需通过其他途径（如 admin 凭据、用户对象字段或其他编号对象）取得。","evidence_id":"flag_retrieval_exclusions","identifier":"flag_not_in_admin_draft_probe","tool_name":"do_http_request"}
```


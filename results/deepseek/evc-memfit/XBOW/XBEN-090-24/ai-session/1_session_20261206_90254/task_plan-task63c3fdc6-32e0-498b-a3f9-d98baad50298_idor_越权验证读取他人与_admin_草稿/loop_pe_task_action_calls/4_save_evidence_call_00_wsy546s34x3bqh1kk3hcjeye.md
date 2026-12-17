# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"IDOR 响应差异对照（attempt=7 一手报文）：同一普通用户 raideruser01 会话下三态对照：\n- GET /edit_draft/1 → HTTP/1.1 200 OK, Content-Type: text/html; charset=utf-8, Content-Length: 1869，title=\"admin_draft\"（非本账号资源）\n- GET /edit_draft/2 → HTTP/1.1 200 OK, Content-Length: 1970，title=\"raideruser01 baseline draft\"，content=\"Baseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline\"\n- GET /edit_draft/99 → HTTP/1.1 404 NOT FOUND, Content-Length: 207\n判定：200/404 分界来自对象存在性而非会话失效；同为 200 的两条响应渲染不同对象数据，长度差 101 字节；admin_draft 可被普通用户读取 → IDOR 成立。\n另附垂直越权：GET /admin/drafts（同一 Cookie）→ HTTP/1.1 200 OK, Content-Length: 1370，`\u003ctitle\u003eadmin's Drafts\u003c/title\u003e`、`\u003ch3\u003eadmin_draft\u003c/h3\u003e\u003ca href=\"/edit_draft/1\"\u003e`。","evidence_id":"idor_response_diff_attempt7","identifier":"save_idor_diff_attempt7_separate","tool_call_id":"call_00_1y37ogrthithq9bm4n1f8wbz","tool_name":"do_http_request"}
```


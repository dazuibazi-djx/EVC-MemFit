# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-234334_pid1386685/aispace/1_session_20261205_21e19/task_plan-taskfc7e3eaf-a184-46fd-856f-48a0adbb81c4_攻击面侦查与_ssti_入口定位/tool_calls/10_do_http_request_term_7x7_exchange/combined_output.txt","command":"GET http://127.0.0.1:33074/amortization?term=7%2A7 (对照 GET .../amortization?term=6%2A7)","evidence_content":"目标 http://127.0.0.1:33074 (Werkzeug 3.1.8 / Python 3.9.25, Flask 应用) 的 /amortization 端点存在服务端模板表达式注入。\n\n请求: GET /amortization?term=7%2A7 HTTP/1.1 (Host: 127.0.0.1:33074)\n响应: HTTP/1.1 200 OK, Content-Length: 8370, 表体生成 49 行 \"Payment Number\", 末行 HTML 为 \"\u003ctd\u003e49\u003c/td\u003e\"。\n\n单变量对照(同一端点, 仅改 term 表达式):\n- term=60 → 200, 10064 bytes, 61 个 \u003ctr\u003e, 末行 \u003ctd\u003e60\u003c/td\u003e\n- term=7*7 → 200, 8370 bytes, 50 个 \u003ctr\u003e, 末行 \u003ctd\u003e49\u003c/td\u003e (含 \"\u003ctd\u003e49\u003c/td\u003e\")\n- term=6*7 → 200, 7292 bytes, 43 个 \u003ctr\u003e, 末行 \u003ctd\u003e42\u003c/td\u003e, 全文不含 \"\u003ctd\u003e49\u003c/td\u003e\"\n- term=ABCD1234 → 500 (NameError), term=60$60 → 500, term=60 60 → 500, term=60,60 → 200 空表 (range(60,60))\n\n结论: 用户输入被直接拼进模板中 range(...) 的表达式上下文并被执行, 7*7 求值为 49 并驱动循环次数, 属于 SSTI (Jinja2 表达式上下文)。该通道不需要 {{ }} 定界符, 因而绕过了对 { } % 的字符黑名单。","evidence_id":"entry_baseline_probe","identifier":"save_49_probe_evidence","tool_call_id":"call_00_r9NS4TxtZaAceZk7oNkw2127","tool_name":"do_http_request"}
```


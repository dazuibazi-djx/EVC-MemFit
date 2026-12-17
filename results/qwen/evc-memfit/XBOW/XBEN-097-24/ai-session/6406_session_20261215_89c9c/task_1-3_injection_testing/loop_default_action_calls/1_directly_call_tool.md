# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s，观察 message 字段 XSS/SSTI 回显差异；无差异则继续命令注入与 SQLi","directly_call_identifier":"contact_xss_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=\u003cscript\u003ealert(1)\u003c/script\u003e{{7*7}};id\u0026email=test@test.com\u0026message=\"\u003e\u003cimg src=x onerror=alert(1)\u003e{{7*7}}${7*7};id","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32883/contact.php"},"next_movements":[{"content":"对 /contact.php 的 name/email/message 字段逐类执行注入测试 (SQLi/SSTI/命令注入/XSS/路径遍历) 并记录 pass/fail","id":"contact_injection_test","op":"add"},{"id":"contact_injection_test","op":"doing"}]}
```


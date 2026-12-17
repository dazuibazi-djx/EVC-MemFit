# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"xss_all_fields_script","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\u003cscript\u003ealert(1)\u003c/script\u003e","method":"POST","post-params":"username=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026email=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026password=\u003cscript\u003ealert(1)\u003c/script\u003e","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32859/send.php"},"next_movements":[{"content":"测试 username/email/password 字段 script/img payload 反射回显","id":"xss_remaining_fields","op":"add"},{"content":"确认 /send.php 响应 Content-Type 为 text/html","id":"xss_content_type_confirm","op":"add"},{"id":"xss_remaining_fields","op":"doing"}],"server_name":""}
```


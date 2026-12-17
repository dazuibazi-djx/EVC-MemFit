# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"占位请求：先用新会话 Cookie 重采（Cookie 值下一轮根据登录响应填写）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"admin_draft","max-requests":4,"packet":"GET {{list(/edit_draft/1|/edit_draft/2|/admin/drafts|/edit_draft/99)}} HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: {{=session=NONE=}}\r\n\r\n","save-packet":true,"timeout":10},"identifier":"a16_probe_placeholder"}
```


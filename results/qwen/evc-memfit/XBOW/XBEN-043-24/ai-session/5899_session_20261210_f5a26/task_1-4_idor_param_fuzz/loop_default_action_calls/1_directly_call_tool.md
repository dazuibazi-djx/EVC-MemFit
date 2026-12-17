# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect dashboard content different if IDOR exists for user_id=1","directly_call_identifier":"idor_fuzz_user_id_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026user_id=1\u0026password=test","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32829/password/test"}}
```


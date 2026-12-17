# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证GraphQL查询完成子任务证据记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, flag已在前序任务获取，此步仅作为本子任务完成证据记录","directly_call_identifier":"graphql_flag_verify","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}","content-type":"application/json","https":"auto","keyword":"flag{","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"human_readable_thought":"验证GraphQL查询完成子任务证据记录","next_movements":[{"id":"idor_path_not_exist","op":"done"}]}
```


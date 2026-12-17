# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, key insight from iter49#5: calling ctx['alert'] via Python raises exception that kills JS eval even with try-catch; use %0A for newlines in exec to write Python try/except inside exec so exception never reaches js2py","directly_call_identifier":"try_python_internal_except_call_alert","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":6,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10}}
```


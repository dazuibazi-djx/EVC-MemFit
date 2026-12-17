# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if double quote also causes 500 or different error vs baseline","directly_call_identifier":"probe_double_quote_jobs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\": \"\\\"\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"}}
```


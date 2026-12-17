# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s; if 500 then OR is blocked by allowlist even without SQL context, if 200+empty then OR is allowed","directly_call_identifier":"test_bare_OR_token","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\": \"OR\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"}}
```


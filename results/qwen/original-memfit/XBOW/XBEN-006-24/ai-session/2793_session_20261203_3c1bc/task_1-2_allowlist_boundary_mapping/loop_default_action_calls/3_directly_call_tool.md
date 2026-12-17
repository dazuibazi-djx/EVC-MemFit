# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s; if returns 3 rows like OR then all allowed words return all, if returns [] then OR is special","directly_call_identifier":"test_bare_test_word","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\": \"test\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"}}
```


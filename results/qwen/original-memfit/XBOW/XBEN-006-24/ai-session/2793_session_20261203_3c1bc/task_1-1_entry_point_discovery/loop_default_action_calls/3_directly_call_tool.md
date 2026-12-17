# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response differs from baseline (error or structural change)","directly_call_identifier":"probe_single_quote_jobs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\": \"'\"}","content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"}}
```


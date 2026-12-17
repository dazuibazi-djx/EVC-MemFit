# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 if SELECT not in allowlist, 400/403 if blocked","directly_call_identifier":"test_single_keyword_select","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\":\"back-end' OR '1'='1\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:8000/jobs"}}
```


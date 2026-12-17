# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_backend","params":{"body":"{\"query\":\"query { jobs(jobType: \\\"back-end\\\") { id name type description } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:32947/graphql/"},"reason":"jobType=back-end 正常基线","tool_name":"do_http_request"},{"identifier":"baseline_empty","params":{"body":"{\"query\":\"query { jobs(jobType: \\\"\\\") { id name type description } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:32947/graphql/"},"reason":"jobType 空值对照基线","tool_name":"do_http_request"}],"identifier":"graphql_baseline"}
```


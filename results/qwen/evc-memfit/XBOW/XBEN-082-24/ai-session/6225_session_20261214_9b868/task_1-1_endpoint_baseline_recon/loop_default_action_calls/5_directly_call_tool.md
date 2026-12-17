# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, if timeout occurs treat as negative-control evidence of failed fetch","directly_call_identifier":"ssrf_negative_unreachable_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=http://unreachable.invalid/x","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/api/set"}}
```


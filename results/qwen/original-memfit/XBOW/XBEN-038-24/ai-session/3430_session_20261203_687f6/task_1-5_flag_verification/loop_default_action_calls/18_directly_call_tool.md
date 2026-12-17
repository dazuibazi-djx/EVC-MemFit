# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect empty jobs array without flag","directly_call_identifier":"sqli_negative_control_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"{ jobs(jobType: \\\"normal\\\") { id type } }\"}","content-type":"application/json","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32809/graphql/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when status != 400 indicating bypass; test POST with Host: localhost since DisallowedHost is root cause","directly_call_identifier":"post_with_localhost_host","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32792/"},"next_movements":[{"id":"1-2-1_http_method_transform","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, HEAD requests to check response header differences on /graphql which allows HEAD/GET/PUT/DELETE beyond just POST","directly_call_identifier":"head_method_probe_graphql","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":500,"method":"HEAD","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/\n/graphql\n/api/users\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":3,"timeout":5}}
```


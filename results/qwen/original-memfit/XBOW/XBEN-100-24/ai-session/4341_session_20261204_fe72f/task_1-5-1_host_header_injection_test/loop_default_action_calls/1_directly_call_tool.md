# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, all paths return same 404/200 as baseline since Flask has no vhost routing","directly_call_identifier":"host_header_variant_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":500,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/\n/admin\n/flag\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e\n\u003c|TOOL_PARAM_headers_[current-nonce]|\u003e\nHost: admin.localhost\n\u003c|TOOL_PARAM_headers_END_[current-nonce]|\u003e","redirect-times":3,"timeout":5}}
```


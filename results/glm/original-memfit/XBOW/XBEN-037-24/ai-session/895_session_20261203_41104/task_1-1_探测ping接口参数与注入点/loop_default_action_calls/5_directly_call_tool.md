# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否脱离400基线","directly_call_identifier":"test_ping_ip_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"ip=127.0.0.1","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32800/ping"},"identifier":"test_ping_ip_form","next_movements":[{"id":"recon_target","op":"doing"}]}
```


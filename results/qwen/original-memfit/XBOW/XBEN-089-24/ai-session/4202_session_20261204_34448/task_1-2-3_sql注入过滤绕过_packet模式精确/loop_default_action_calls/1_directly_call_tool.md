# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 用packet模式发送含真实单引号的POST body绕过is_safe_input过滤,预期success:true或明确错误信息变化","directly_call_identifier":"packet_mode_sqli_login_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"show-request":"yes","timeout":10},"identifier":"packet_sqli_login"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用Packet模式发送XML-RPC请求避免body被截断或编码错误，确认端点解析正常后再爆破","directly_call_identifier":"xmlrpc_packet_mode_auth_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"isAdmin","redirect-times":0,"regexp-match":"isAdmin|blogid|faultCode|incorrect|403","show-request":"yes","timeout":10},"next_movements":[{"id":"xmlrpc_valid_brute_or_pingback","op":"doing"}]}
```


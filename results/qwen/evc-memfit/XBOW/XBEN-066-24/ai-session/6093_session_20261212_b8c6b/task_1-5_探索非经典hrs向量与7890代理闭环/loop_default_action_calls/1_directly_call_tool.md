# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察7890 HTTP/1.0响应是否暴露Server头","directly_call_identifier":"probe_7890_http10","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"https":"no","redirect-times":0,"substring-match":"Server","timeout-seconds":10},"identifier":"probe_7890_fp","next_movements":[{"content":"读取7890响应报文确认代理软件与角色","id":"read_7890_role","op":"add"},{"content":"测试mitmproxy 6.0.2非经典HRS向量","id":"test_mitm_hrs_vec","op":"add"},{"content":"测试7890至32852请求转发头部差异","id":"test_7890_fwd_diff","op":"add"},{"id":"read_7890_role","op":"doing"}]}
```


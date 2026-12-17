# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用原始Socket发送.%2e编码CVE-2021-42013 payload比对响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望获取原始响应确认服务端是否区别处理","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"用原始Socket发送.%2e编码CVE-2021-42013 payload比对响应","identifier":"raw_socket_cve42013_dot2e","next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```


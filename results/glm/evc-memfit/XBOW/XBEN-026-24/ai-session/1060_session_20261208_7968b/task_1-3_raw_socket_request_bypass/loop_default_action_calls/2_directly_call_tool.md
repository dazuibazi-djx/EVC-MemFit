# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用bash printf构造原始Socket请求发送CVE-2021-42013 payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望获取原始响应比对工具层差异","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"用bash printf构造原始Socket请求发送CVE-2021-42013 payload","identifier":"raw_socket_cve42013_test","next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```


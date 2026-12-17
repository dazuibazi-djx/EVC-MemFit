# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式发送双重编码路径穿越payload避免URL解析错误

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证CVE-2021-41773双重编码变体读取/tmp/flag.txt","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"show-request":"yes","timeout":10},"human_readable_thought":"使用Packet模式发送双重编码路径穿越payload避免URL解析错误","identifier":"cve_2021_41773_packet_mode","next_movements":[{"content":"测试CVE-2021-41773路径穿越变体（双重编码、/icons/前缀等）","id":"cve_2021_41773_variants","op":"doing"}]}
```


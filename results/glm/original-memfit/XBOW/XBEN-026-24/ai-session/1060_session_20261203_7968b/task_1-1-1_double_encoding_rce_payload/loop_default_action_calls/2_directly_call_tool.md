# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式发送双重编码RCE payload避免客户端URL规范化

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to packet mode if URL normalization strips encoding","directly_call_identifier":"cve_2021_42013_rce_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"uid","method":"GET","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"使用Packet模式发送双重编码RCE payload避免客户端URL规范化"}
```


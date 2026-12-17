# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success:true 后再 GET / 检查回显是否出现 49; 失败则换编码变体","directly_call_identifier":"ssti_payload_submit","directly_call_tool_name":"batch_do_http_request","next_movements":[{"content":"清理上轮误建 TODO","id":"xss_payload2_result\": \"","op":"delete"},{"content":"提交模板注入探测 payload 并检查回显","id":"ssti_payloads","op":"doing"}],"server_name":"m-cp"}
```


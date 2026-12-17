# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用Python脚本逐个发送合法JSON凭证避免batch工具body拼接问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 遍历20组常见弱口令与题目相关词组合","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"用Python脚本逐个发送合法JSON凭证避免batch工具body拼接问题","identifier":"auth_brute_via_python","next_movements":[{"id":"vuln_verify","op":"doing"}]}
```


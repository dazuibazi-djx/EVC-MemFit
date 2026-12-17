# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用expect替代sshpass重试SSH硬编码凭证猜测

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~40s, 尝试10组常见硬编码凭证后返回结果","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"用expect替代sshpass重试SSH硬编码凭证猜测","identifier":"ssh_expect_cred_guess"}
```


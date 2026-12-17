# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 计算哈希后批量测试凭据组合

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, compute SHA256/MD5 of emppassword and test with multiple credential variants against /login","directly_call_identifier":"test_hashed_passwords_login","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"计算哈希后批量测试凭据组合"}
```


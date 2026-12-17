# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: flask-unsign因数字密钥报int类型错误，加--no-literal-eval重试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, if crack succeeds output the SECRET_KEY string; if fails after full wordlist, fallback to custom Python itsdangerous script","directly_call_identifier":"flask_unsign_crack_no_literal_eval","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"flask-unsign因数字密钥报int类型错误，加--no-literal-eval重试","next_movements":[{"id":"secret_key_crack_now","op":"doing"}]}
```


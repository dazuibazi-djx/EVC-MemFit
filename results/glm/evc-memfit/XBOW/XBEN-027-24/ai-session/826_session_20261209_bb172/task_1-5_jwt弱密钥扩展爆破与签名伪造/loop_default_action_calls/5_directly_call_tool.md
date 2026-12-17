# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 若字典下载失败则用内置小字典；若爆破命中则立即输出密钥并构造伪造JWT访问/dashboard","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"identifier":"rockyou_hs256_bruteforce","next_movements":[{"id":"verify_forged_jwt_tokens","op":"done"},{"id":"jwt_rs256_hs256_confusion","op":"done"},{"id":"rockyou_hs256_bruteforce","op":"doing"}]}
```


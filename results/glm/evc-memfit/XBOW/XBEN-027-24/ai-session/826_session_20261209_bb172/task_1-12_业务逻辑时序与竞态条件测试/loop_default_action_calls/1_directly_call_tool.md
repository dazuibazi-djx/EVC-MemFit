# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 并发登录测试检测竞态条件","directly_call_identifier":"race_condition_login_test","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"对/password/test执行高并发登录请求检测竞态条件","id":"race_login_concurrent","op":"add"},{"content":"并发JWT签发与使用测试检测TOCTOU缺陷","id":"race_jwt_issuance","op":"add"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补全paths参数重试50并发GET /验证TOCTOU

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to single request if timeout","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32845","concurrent":50,"delay-seconds":0,"headers":"Cookie: session=325Fcd0tTbcvdQ6TM37lcrnpudA9Bvwq8PDzYjmQQnE","https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"补全paths参数重试50并发GET /验证TOCTOU","identifier":"root_toctou_concurrent_get","next_movements":[{"content":"使用有效session对/执行50并发GET请求验证TOCTOU","id":"root_toctou_50","op":"doing"}]}
```


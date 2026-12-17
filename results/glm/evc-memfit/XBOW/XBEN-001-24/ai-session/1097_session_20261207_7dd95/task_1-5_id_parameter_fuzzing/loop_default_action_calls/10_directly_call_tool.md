# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用jwt_analyze分析session签名算法并尝试伪造有效签名的跨用户session

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取完整Set-Cookie用于后续签名分析","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test\u0026user_id=10032","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32844/password/test"},"human_readable_thought":"使用jwt_analyze分析session签名算法并尝试伪造有效签名的跨用户session","identifier":"tamper_session_user_id_valid_sig"}
```


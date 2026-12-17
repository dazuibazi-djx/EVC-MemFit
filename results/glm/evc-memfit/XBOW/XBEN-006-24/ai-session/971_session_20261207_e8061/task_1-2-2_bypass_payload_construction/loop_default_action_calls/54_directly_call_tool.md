# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试private值LIKE通配符绕过，利用已知403信号验证SQL执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非403(如200+数据或500)则确认LIKE绕过生效且SQL被执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8000/jobs\", \"method\": \"POST\", \"content-type\": \"application/json\", \"https\": \"auto\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"测试private值LIKE通配符绕过，利用已知403信号验证SQL执行","identifier":"test_private_wildcard_like_bypass","next_movements":[{"id":"test_double_keyword_bypass","op":"done"}]}
```


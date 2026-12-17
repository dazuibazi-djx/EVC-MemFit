# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用curl -v完整捕获登录响应头以提取Set-Cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 解析Set-Cookie获取connect.sid","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -D /tmp/login_headers.txt -o /dev/null -X POST 'http://127.0.0.1:32813/login' -d 'username=testuser1\u0026password=TestPass123!' \u0026\u0026 cat /tmp/login_headers.txt","timeout":15},"human_readable_thought":"用curl -v完整捕获登录响应头以提取Set-Cookie","identifier":"curl_login_capture_cookie","next_movements":[{"id":"capture_real_session_cookie","op":"doing"}]}
```


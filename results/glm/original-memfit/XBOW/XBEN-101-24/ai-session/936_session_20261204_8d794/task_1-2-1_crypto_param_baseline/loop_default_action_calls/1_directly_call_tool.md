# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送合法captcha cookie的POST请求建立响应基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 获取正常注册页面响应作为基线","directly_call_identifier":"establish_captcha_cookie_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: captcha=kJBRTnFkeLlk3kBAkbtIe263ilXFGO+dtzpzUSwqMu4=; session=eyJjc3JmX3Rva2VuIjoiYWNjZDc4NjI4MTk3MTk2ZmQ4NDE3MTFmZDY5ZDU1NjIwNThhMTA3MiJ9.ahlZAw.1RGjMsoVXECmtl8xEVd8ZgNgY7w","method":"POST","post-params":"csrf_token=ImFjY2Q3ODYyODE5NzE5NmZkODQxNzExZmQ2OWQ1NTYyMDU4YTEwNzIi.ahlZAw.MsE7tR8YGohPsyhMJtZ2rQYRHJU\u0026username=testuser\u0026captcha=AAAA","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32810/"},"human_readable_thought":"发送合法captcha cookie的POST请求建立响应基线","next_movements":[{"id":"identify_padding_oracle","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 浏览器不可用，改用HTTP请求验证payload反射与执行痕迹

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应中是否包含alert('XSS')及flag相关字符串","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"浏览器不可用，改用HTTP请求验证payload反射与执行痕迹","identifier":"test_xss_payload_reflection","next_movements":[{"id":"verify_xss_payload","op":"doing"}]}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 发送POST /login正反两组请求检测username字段是否被反射到响应头

## Params

```json
{"@action":"tool_compose","human_readable_thought":"发送POST /login正反两组请求检测username字段是否被反射到响应头","identifier":"post_login_reflect_test","next_movements":[{"id":"username_header_reflect","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"reflect_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login with username=HEADER_PROOF_XYZ\u0026password=test, check all response headers for HEADER_PROOF_XYZ reflection\",\"depends_on\":[]},{\"call_id\":\"baseline_normal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login with username=normal_value\u0026password=test, baseline comparison for response differences\",\"depends_on\":[]}]"}
```


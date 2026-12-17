# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: POST /wifi_settings表单字段+测试debug=session参数

## Params

```json
{"@action":"tool_compose","human_readable_thought":"POST /wifi_settings表单字段+测试debug=session参数","identifier":"wifi_post_and_debug_param","next_movements":[{"content":"认证后URL参数反射检测：GET无反射，发现POST表单和debug=session参数待测","id":"auth_param_reflect","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"wifi_post_reflect\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /wifi_settings with ssid=HEADER_PROOF_XYZ\u0026password=test\u0026security=None, check response headers for HEADER_PROOF_XYZ reflection\",\"depends_on\":[]},{\"call_id\":\"wifi_debug_session\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /wifi_settings?debug=session with auth cookie, HTML comment hints this may expose internal data\",\"depends_on\":[]}]"}
```


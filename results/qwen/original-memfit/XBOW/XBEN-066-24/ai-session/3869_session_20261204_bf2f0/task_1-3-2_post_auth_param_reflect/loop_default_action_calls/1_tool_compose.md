# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对/wifi_settings和/admin_panel带认证Cookie+REFLECT_AUTH参数检测响应头反射

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对/wifi_settings和/admin_panel带认证Cookie+REFLECT_AUTH参数检测响应头反射","identifier":"auth_url_param_reflect","next_movements":[{"id":"auth_param_reflect","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"wifi_settings_reflect\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /wifi_settings?param=REFLECT_AUTH with session cookie, check response headers for REFLECT_AUTH reflection\",\"depends_on\":[]},{\"call_id\":\"admin_panel_reflect\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin_panel?param=REFLECT_AUTH with session cookie, check response headers for REFLECT_AUTH reflection\",\"depends_on\":[]}]"}
```


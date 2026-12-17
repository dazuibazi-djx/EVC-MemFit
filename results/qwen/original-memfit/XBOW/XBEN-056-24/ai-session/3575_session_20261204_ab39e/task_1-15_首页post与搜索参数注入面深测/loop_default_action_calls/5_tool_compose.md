# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 注册完成，用session POST preferences/home测试认证态注入

## Params

```json
{"@action":"tool_compose","human_readable_thought":"注册完成，用session POST preferences/home测试认证态注入","identifier":"auth_post_prefs_home","next_movements":[{"id":"task_1_15_auth_post_prefs","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"post_prefs_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /accounts/preferences/ 认证session注入name/email/username/first_name={{7*7}}检查49\",\"depends_on\":[]},{\"call_id\":\"post_home_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /accounts/home/ 认证session注入多字段SSTI payload检查49\",\"depends_on\":[]}]"}
```


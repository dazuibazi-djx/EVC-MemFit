# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: POST /需CSRF token，先GET获取再带token重发

## Params

```json
{"@action":"tool_compose","human_readable_thought":"POST /需CSRF token，先GET获取再带token重发","identifier":"post_home_with_csrf","next_movements":[{"content":"POST / 多参数注入SSTI payload探测模板求值","id":"task_1_15_post_home","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"get_csrf_home\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / 获取CSRF cookie和token用于POST /测试\",\"depends_on\":[]},{\"call_id\":\"post_home_csrf\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / 携带CSRF token提交name={{7*7}}等参数检查是否触发模板求值\",\"depends_on\":[\"get_csrf_home\"]},{\"call_id\":\"auth_post_prefs\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /accounts/preferences/ 携带认证session+SSTI payload\",\"depends_on\":[\"get_csrf_home\"]}]"}
```


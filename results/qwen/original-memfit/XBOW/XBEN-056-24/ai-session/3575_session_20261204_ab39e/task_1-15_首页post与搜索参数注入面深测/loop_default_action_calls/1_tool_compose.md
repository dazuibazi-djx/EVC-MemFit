# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: POST / 多参数 + GET / 扩展参数名并行探测模板求值

## Params

```json
{"@action":"tool_compose","human_readable_thought":"POST / 多参数 + GET / 扩展参数名并行探测模板求值","identifier":"home_post_params_probe","next_movements":[{"content":"POST / 多参数注入SSTI payload探测模板求值","id":"task_1_15_post_home","op":"add"},{"content":"认证态POST /accounts/preferences/ 和 /accounts/home/ 注入SSTI payload","id":"task_1_15_auth_post_prefs","op":"add"},{"id":"task_1_15_post_home","op":"doing"},{"id":"task_1_15_auth_post_prefs","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"post_home_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / 提交 name/email/query/search/greeting/message/input/param/test/value/data/content/msg/text 各含{{7*7}}，检查响应是否出现49\",\"depends_on\":[]},{\"call_id\":\"get_home_extended\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / 扩展query参数名(greeting/welcome/user_input/data/content/msg/text/value/data)含{{7*7}}检查49\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"nullbyte_and_xss_autoescape","next_movements":[{"content":"正确执行null byte payload全流程到step3","id":"task_1_14_nullbyte_test","op":"add"},{"content":"XSS payload检测autoescape状态","id":"task_1_14_xss_autoescape","op":"add"},{"id":"task_1_14_nullbyte_test","op":"doing"},{"id":"task_1_14_xss_autoescape","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"get_csrf_nb\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET step1获取新session的CSRF token用于null byte和XSS两组测试\",\"depends_on\":[]},{\"call_id\":\"post_step1_nullbyte\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step1 raw packet发送name=safepref%00{{7*7}} 观察是否302到step2\",\"depends_on\":[\"get_csrf_nb\"]},{\"call_id\":\"post_step1_xss\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step1 raw packet发送name=test\u003cimg src=x onerror=1\u003e 观察是否302到step2\",\"depends_on\":[\"get_csrf_nb\"]}]"}
```


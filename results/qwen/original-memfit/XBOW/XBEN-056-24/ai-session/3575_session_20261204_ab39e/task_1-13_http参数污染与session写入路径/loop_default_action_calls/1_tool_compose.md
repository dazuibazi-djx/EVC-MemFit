# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 先获取CSRF token，然后并行发送HPP正向/反向/null byte三种payload

## Params

```json
{"@action":"tool_compose","human_readable_thought":"先获取CSRF token，然后并行发送HPP正向/反向/null byte三种payload","identifier":"hpp_step1_csrf_and_test","next_movements":[{"content":"执行HPP正向/反向/null byte三组POST step1测试","id":"task_1_13_hpp_tests","op":"add"},{"id":"task_1_13_hpp_tests","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"get_csrf\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/register/step1/ 获取新session的csrfmiddlewaretoken，返回body中input name=csrfmiddlewaretoken的value\",\"depends_on\":[],\"allow_fail\":false},{\"call_id\":\"hpp_forward\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step1 with name=safepref\u0026name={{7*7}} (正向HPP，验证是否第一个值通过校验而最后一个值被存储到session)，预期302到step2\",\"depends_on\":[\"get_csrf\"],\"allow_fail\":true},{\"call_id\":\"hpp_reverse\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step1 with name={{7*7}}\u0026name=safepref (反向HPP，预期最后一个safepref通过校验)\",\"depends_on\":[\"get_csrf\"],\"allow_fail\":true},{\"call_id\":\"nullbyte\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step1 with name=safepref%00{{7*7}} (null byte截断测试)\",\"depends_on\":[\"get_csrf\"],\"allow_fail\":true}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试task1-8未覆盖的新方法触发Django 500

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试task1-8未覆盖的新方法触发Django 500","identifier":"trigger_500_new_methods","next_movements":[{"content":"尝试畸形session/超长字段/wizard步骤篡改触发Django层500","id":"task_1_13_trigger_500_attempts","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"t1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/register/step1/ with malformed sessionid cookie (invalid base64) to trigger SessionStore decode error and Django 500 traceback\",\"depends_on\":[]},{\"call_id\":\"t2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /accounts/register/step1/ with name=999999chars to trigger DataError/CharField overflow at Django layer (not form validation)\",\"depends_on\":[]},{\"call_id\":\"t3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/register/step3/ with tampered sessionid that has valid format but corrupt data to trigger session deserialization exception\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 4组无效Cookie同质探测鉴权端点

## Params

```json
{"@action":"tool_compose","human_readable_thought":"4组无效Cookie同质探测鉴权端点","identifier":"negative_cookie_control","tool_compose_payload":"[{\"call_id\":\"cookie_empty\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/1/jobs with Cookie: access_token= (empty value)\",\"depends_on\":[]},{\"call_id\":\"cookie_invalid_base64\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/1/jobs with Cookie: access_token=Bearer !!!invalid!!!\",\"depends_on\":[]},{\"call_id\":\"cookie_no_header\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/1/jobs with no Cookie header at all\",\"depends_on\":[]},{\"call_id\":\"cookie_garbage_b64\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/1/jobs with Cookie: access_token=Bearer Z2FyYmFnZQ== (base64 of garbage)\",\"depends_on\":[]}]"}
```


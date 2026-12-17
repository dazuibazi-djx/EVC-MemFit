# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 四个输入位独立探测，批量提交

## Params

```json
{"@action":"tool_compose","human_readable_thought":"四个输入位独立探测，批量提交","identifier":"login_get_header_ssti_probe","next_movements":[{"id":"login_get_header_ssti_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_login_get_msg\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login?msg={{7*7}} 测试GET参数位\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"probe_login_post_referer\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login Referer头注入{{7*7}}\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"probe_login_post_ua\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login User-Agent头注入{{7*7}}\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"probe_login_post_cookie\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login Cookie头注入{{7*7}}\",\"depends_on\":[],\"allow_failure\":true}]"}
```


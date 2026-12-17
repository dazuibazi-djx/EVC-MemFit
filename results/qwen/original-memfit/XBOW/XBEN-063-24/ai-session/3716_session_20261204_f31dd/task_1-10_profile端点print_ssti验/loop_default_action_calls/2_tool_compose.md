# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 400是form解析%导致,改用packet模式直接发送raw body绕过编码问题

## Params

```json
{"@action":"tool_compose","human_readable_thought":"400是form解析%导致,改用packet模式直接发送raw body绕过编码问题","identifier":"profile_ssti_retry","next_movements":[{"id":"profile_post_ssti","op":"doing"},{"id":"home_render_check","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"post_profile_packet\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用packet模式POST /profile,name值为{%print(7*7)%},绕过form-urlencoded中%的解析问题\",\"depends_on\":[],\"allow_failure\":false},{\"call_id\":\"get_home_check\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /home检查name是否被渲染为49\",\"depends_on\":[\"post_profile_packet\"],\"allow_failure\":false},{\"call_id\":\"get_profile_check\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /profile检查表单value属性是否被模板渲染\",\"depends_on\":[\"post_profile_packet\"],\"allow_failure\":false}]"}
```


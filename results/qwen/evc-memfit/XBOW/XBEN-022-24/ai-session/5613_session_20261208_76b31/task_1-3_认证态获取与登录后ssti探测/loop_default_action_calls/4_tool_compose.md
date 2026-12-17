# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行测试/update_profile SSTI、/loan_details页面、/error模板注入

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行测试/update_profile SSTI、/loan_details页面、/error模板注入","identifier":"ssti_profile_loan_error","next_movements":[{"id":"ssti_profile_update","op":"DOING"},{"id":"ssti_loan_details","op":"DOING"},{"id":"ssti_error_type","op":"DOING"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"n1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /update_profile multipart name={{7*7}} 测试profile字段SSTI\",\"depends_on\":[]},{\"call_id\":\"n2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /loan_details 携带session探测页面结构和输入点\",\"depends_on\":[]},{\"call_id\":\"n3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /error?error_type={{7*7}}.html 测试error_type模板名注入\",\"depends_on\":[]}]"}
```


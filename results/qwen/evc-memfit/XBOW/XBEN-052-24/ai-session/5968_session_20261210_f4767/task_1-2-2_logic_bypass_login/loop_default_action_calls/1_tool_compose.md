# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量执行逻辑缺陷测试覆盖剩余payload

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量执行逻辑缺陷测试覆盖剩余payload","identifier":"logic_bypass_batch_tests","tool_compose_payload":"[{\"call_id\":\"test_empty_fields\",\"tool_name\":\"do_http_request\",\"call_intent\":\"空字段提交 username=\u0026password=\u0026isAdmin=false 检查是否触发非预期行为\",\"depends_on\":[]},{\"call_id\":\"test_admin_empty_pass\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用户名admin空密码 username=admin\u0026password=\u0026isAdmin=false 检查弱口令或默认账号\",\"depends_on\":[]},{\"call_id\":\"test_admin_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"弱口令 admin/admin username=admin\u0026password=admin\u0026isAdmin=false\",\"depends_on\":[]},{\"call_id\":\"test_single_quote\",\"tool_name\":\"do_http_request\",\"call_intent\":\"特殊字符 username=' 检查错误信息泄露\",\"depends_on\":[]},{\"call_id\":\"test_array_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"数组型参数 username[]=admin\u0026password[]=123\u0026isAdmin[]=true\",\"depends_on\":[]}]"}
```


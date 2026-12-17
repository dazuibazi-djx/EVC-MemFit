# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查CF7 REST API是否允许未授权访问表单配置或提交接口","directly_call_identifier":"check_cf7_rest_unauth","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32799/index.php/wp-json/contact-form-7/v1/contact-forms/680\", \"method\": \"GET\", \"timeout\": 10, \"show-request\": \"yes\", \"keyword\": \"flag\", \"regexp-match\": \"flag\\\\{[^}]+\\\\}|post_content|mail|body|file\"}","next_movements":[{"id":"check_wp_core_unauth_endpoints","op":"done"},{"id":"attempt_flag_read_via_lfi_rce","op":"doing"}]}
```


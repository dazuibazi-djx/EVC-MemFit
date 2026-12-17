# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/sku_add.php的Twig SSTI，因search参数已排除

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含49或Twig错误","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku={{7*7}}\u0026name=test\u0026description=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"human_readable_thought":"测试/sku_add.php的Twig SSTI，因search参数已排除","identifier":"twig_ssti_add_test","next_movements":[]}
```


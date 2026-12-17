# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证写入的SSTI payload是否在列表页渲染时触发RCE

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含49或命令执行结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"human_readable_thought":"验证写入的SSTI payload是否在列表页渲染时触发RCE","identifier":"twig_ssti_add_name_rce","next_movements":[]}
```


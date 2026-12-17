# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查扰动值是否未转义回显，随后收口任务","directly_call_identifier":"check_reflected_special_chars","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"next_movements":[{"content":"核对 sku_system.php 对扰动值的回显形态","id":"add_system_behavior_1_3_3","op":"doing"}]}
```


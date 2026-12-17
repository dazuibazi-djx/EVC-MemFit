# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察扰动值提交后的302与后续读取回显","directly_call_identifier":"add_special_char_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku=SKU-1002\u0026name=q'\"test\u003c\u003e\u0026description=quote' double\" angle\u003c\u003e $cmd","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"content":"sku_add.php 扰动值提交测试，观察报错或未转义回显","id":"add_system_behavior_1_3_3","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察不同 data 值的 valid 翻转规律，累积扰动矩阵","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_validation?data=VAL789","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"identifier":"validation_data_val789","next_movements":[{"content":"sku_validation?data= 扰动矩阵：恒真值/特殊字符/长度类型/JSON 值逐一测试并总结翻转规律","id":"validation_data_matrix_1_3_4","op":"add"}]}
```


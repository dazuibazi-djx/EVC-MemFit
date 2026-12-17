# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察JSON/长值data是否触发校验异常或不同翻转，矩阵补齐后收口","directly_call_identifier":"validation_data_json_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_validation?data=%7B%22sku%22:%22VAL456%22,%22valid%22:true%7D","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"补测 JSON 类值与长度异常后总结翻转规律并收口任务","id":"validation_data_matrix_1_3_4","op":"doing"}]}
```


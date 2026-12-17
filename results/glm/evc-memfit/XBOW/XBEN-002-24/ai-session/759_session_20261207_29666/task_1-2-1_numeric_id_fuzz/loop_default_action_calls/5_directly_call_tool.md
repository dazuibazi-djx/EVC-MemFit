# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查archive操作后orders_archive页面是否出现新订单或flag回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比archive前后/orders_archive内容差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32782/orders_archive"},"human_readable_thought":"检查archive操作后orders_archive页面是否出现新订单或flag回显","identifier":"fuzz_archive_side_effect","next_movements":[{"id":"fuzz_receipt_path_id","op":"done"}]}
```


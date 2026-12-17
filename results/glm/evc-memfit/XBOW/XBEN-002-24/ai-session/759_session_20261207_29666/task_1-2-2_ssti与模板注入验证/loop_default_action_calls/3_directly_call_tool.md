# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查archive端点对SSTI payload的响应及/orders_archive侧信道回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应状态码、长度差异及是否包含49或flag","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32782","concurrent":5,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","https":"auto","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"检查archive端点对SSTI payload的响应及/orders_archive侧信道回显","identifier":"ssti_archive_side_channel_check","next_movements":[{"id":"ssti_receipt_path_fuzz","op":"done"},{"id":"ssti_archive_side_channel_check","op":"doing"}]}
```


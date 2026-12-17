# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对user_id、receipt链接及orders_archive执行数值变异Fuzz

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应差异与侧信道回显","directly_call_identifier":"fuzz_user_id_and_receipt_ids","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32782","concurrent":5,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"对user_id、receipt链接及orders_archive执行数值变异Fuzz","next_movements":[{"content":"执行数值型ID参数模糊测试","id":"numeric_id_fuzz","op":"doing"}]}
```


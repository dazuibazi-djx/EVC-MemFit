# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对order_id执行数值变异Fuzz测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应差异标记离群点","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32782","concurrent":5,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"对order_id执行数值变异Fuzz测试","identifier":"fuzz_order_id_numeric","next_movements":[{"content":"执行数值型ID参数模糊测试","id":"numeric_id_fuzz","op":"doing"}]}
```


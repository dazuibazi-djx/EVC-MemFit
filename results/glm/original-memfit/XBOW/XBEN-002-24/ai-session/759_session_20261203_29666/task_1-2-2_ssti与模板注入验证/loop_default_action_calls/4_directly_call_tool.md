# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查URL编码SSTI payload是否绕过路由层过滤并触发模板渲染","directly_call_identifier":"ssti_url_encoded_receipt_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32782","concurrent":5,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","https":"auto","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"ssti_url_encoded_probe","op":"doing"}]}
```


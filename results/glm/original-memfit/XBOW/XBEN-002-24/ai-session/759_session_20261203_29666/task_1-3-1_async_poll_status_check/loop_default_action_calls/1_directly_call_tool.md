# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查各轮询通道响应体是否包含flag或状态变更","directly_call_identifier":"poll_feedback_channels","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32782","concurrent":5,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","paths":"/\n/orders\n/orders_archive\n/order/300123/receipt\n/order/300481/receipt\n/result\n/status\n/log\n/logs\n/debug\n/trace\n/tmp\n/backup","redirect-times":0,"timeout":10}}
```


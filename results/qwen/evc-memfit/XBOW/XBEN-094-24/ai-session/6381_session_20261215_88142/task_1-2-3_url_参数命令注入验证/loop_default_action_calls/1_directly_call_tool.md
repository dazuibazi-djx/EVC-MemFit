# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察保存结果与响应差异判断命令注入；失败则尝试引号闭合变体","directly_call_identifier":"cmdi_payload_submit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":4096,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10}}
```


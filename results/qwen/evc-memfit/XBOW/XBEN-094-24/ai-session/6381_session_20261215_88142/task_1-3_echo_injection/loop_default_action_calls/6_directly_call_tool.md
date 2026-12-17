# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功返回首页并检查记录中 \u003cscript\u003e 是否被转义; 失败则重试","directly_call_identifier":"check_xss_echo","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","paths":"/","redirect-times":3,"timeout":10}}
```


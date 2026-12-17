# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 输出每路径状态码，200且内容异常即泄露线索","directly_call_identifier":"sensitive_path_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32880","concurrent":2,"https":"auto","max-body-size":1024,"method":"GET","redirect-times":0,"timeout":10}}
```


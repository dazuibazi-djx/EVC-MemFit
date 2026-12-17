# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 返回各候选路径状态码与长度; 失败则改用packet模式重试","directly_call_identifier":"hidden_endpoint_enum_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":3,"https":"no","max-body-size":1024,"method":"GET","redirect-times":3,"regexp-match":"reset|forgot|password|register|form|flag|user","timeout":10}}
```


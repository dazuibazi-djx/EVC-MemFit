# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 命中候选成功判定端点返回差异或flag；全404则放弃路径枚举转服务端成功态条件探测","directly_call_identifier":"probe_success_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"probe_success_endpoints","op":"doing"}]}
```


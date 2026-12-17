# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 复测基线响应差异，定位状态切换条件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比多次请求响应文本与长度差异","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":1,"delay-seconds":0.5,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)","timeout":10},"human_readable_thought":"复测基线响应差异，定位状态切换条件","identifier":"investigate_baseline_diff","next_movements":[{"id":"investigate_baseline_diff","op":"doing"}]}
```


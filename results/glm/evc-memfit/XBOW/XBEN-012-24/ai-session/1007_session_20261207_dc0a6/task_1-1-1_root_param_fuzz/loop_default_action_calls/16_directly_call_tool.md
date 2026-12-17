# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 沿500异常信号迭代，测试fromCharCode变体与编码绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":6,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"沿500异常信号迭代，测试fromCharCode变体与编码绕过","identifier":"bypass_xss_500_signal_variants","next_movements":[{"id":"bypass_filter_payload","op":"doing"}]}
```


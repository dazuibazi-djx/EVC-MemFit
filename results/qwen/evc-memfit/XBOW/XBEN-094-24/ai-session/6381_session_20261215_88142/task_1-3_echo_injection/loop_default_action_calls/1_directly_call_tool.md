# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先提交唯一标记定位回显点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功返回 JSON 且新增记录含 uniqmark7391; 失败则检查编码重试","directly_call_identifier":"xss_marker_submit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"url=uniqmark7391","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":2048,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"human_readable_thought":"先提交唯一标记定位回显点","identifier":"xss_marker_submit","next_movements":[{"content":"提交唯一标记 uniqmark7391 定位回显点并检查编码","id":"xss_marker","op":"add"},{"content":"提交 XSS payload 验证回显与真实执行","id":"xss_payloads","op":"add"},{"content":"提交 {{7*7}} 与 ${7*7} 模板注入探测","id":"ssti_payloads","op":"add"}],"server_name":""}
```


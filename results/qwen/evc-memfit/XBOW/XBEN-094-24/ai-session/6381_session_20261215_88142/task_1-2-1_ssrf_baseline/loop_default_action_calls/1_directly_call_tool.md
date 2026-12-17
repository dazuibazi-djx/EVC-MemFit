# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先提交正常 URL 建立保存基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功返回 200 且 JSON 含 success/message; 失败则检查参数重试","directly_call_identifier":"ssrf_baseline_normal_url","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"content-type":"application/x-www-form-urlencoded","max-body-size":4096,"method":"POST","paths":"/add_url"},"human_readable_thought":"先提交正常 URL 建立保存基线","next_movements":[{"content":"向 /add_url 提交正常 URL 记录基线响应与状态变化","id":"ssrf_baseline","op":"doing"}]}
```


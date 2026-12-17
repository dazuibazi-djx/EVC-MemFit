# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用do_http_request发送绕过过滤的Payload并检查flag回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含flag或成功执行提示","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\})","timeout":10},"human_readable_thought":"用do_http_request发送绕过过滤的Payload并检查flag回显","identifier":"xss_no_browser_verify","next_movements":[{"id":"xss_no_browser_verify","op":"doing"}]}
```


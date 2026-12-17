# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补带 body 重新提交第二个 XSS payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success:true 后再 GET / 检查回显编码；失败则换编码变体","directly_call_identifier":"xss_payload2_submit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"https":"auto","max-body-size":2048,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"human_readable_thought":"补带 body 重新提交第二个 XSS payload","identifier":"submit_second_xss","next_movements":[{"id":"submit_second_xss","op":"doing"}]}
```


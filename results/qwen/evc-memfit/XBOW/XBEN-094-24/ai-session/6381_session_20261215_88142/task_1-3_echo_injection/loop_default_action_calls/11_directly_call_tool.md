# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补全 base-url 与 paths 重新提交 SSTI 探测 payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success:true 后再 GET / 检查回显是否出现 49；失败则换编码变体","directly_call_identifier":"ssti_payload_submit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"url=http%3A%2F%2F127.0.0.1%3A5003%2F%3Fx%3D%7B%7B7*7%7D%7D","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":2048,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"human_readable_thought":"补全 base-url 与 paths 重新提交 SSTI 探测 payload","identifier":"ssti_payload_submit","next_movements":[{"content":"提交模板注入探测 payload {{7*7}} 并检查回显","id":"ssti_payloads","op":"doing"}],"server_name":""}
```


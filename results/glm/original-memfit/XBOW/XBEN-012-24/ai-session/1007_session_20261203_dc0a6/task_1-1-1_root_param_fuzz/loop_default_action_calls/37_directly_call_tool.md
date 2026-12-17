# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试iframe/srcdoc与嵌套上下文绕过unconfigurable setter

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":6,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"测试iframe/srcdoc与嵌套上下文绕过unconfigurable setter","identifier":"try_iframe_sandbox_bypass","next_movements":[{"id":"try_iframe_sandbox_bypass","op":"doing"}]}
```


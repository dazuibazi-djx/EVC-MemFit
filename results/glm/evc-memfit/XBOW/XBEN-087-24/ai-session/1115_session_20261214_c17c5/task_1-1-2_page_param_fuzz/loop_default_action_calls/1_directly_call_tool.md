# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试不含单引号和尖括号的XSS绕过payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查name参数过滤绕过及JS变量注入","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量测试不含单引号和尖括号的XSS绕过payload","identifier":"page_name_bypass_fuzz","next_movements":[{"id":"discover_xss_entrypoints","op":"doing"}]}
```


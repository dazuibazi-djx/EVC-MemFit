# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试SQL注入变体及用户名枚举

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应大小是否偏离536字节基线或包含flag/welcome关键字","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"content-type":"application/x-www-form-urlencoded","exclude-size":"536-536","keyword":"flag","method":"POST","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard)","timeout":10},"human_readable_thought":"批量测试SQL注入变体及用户名枚举","identifier":"batch_sqli_variants_test","next_movements":[{"id":"try_sqli_variants","op":"doing"}]}
```


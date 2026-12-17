# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"tloan_baseline","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw7vzg.XZfF5tV0RTumvCsT-zlpl3pdFGU"},"method":"GET","query":{"payment":"212.47","principal":"10000","term":"60"},"timeout":10,"url":"http://127.0.0.1:33009/total_loan_payments"},"reason":"获取 /total_loan_payments 正常基线响应","tool_name":"do_http_request"},{"identifier":"tloan_ssti_math","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw7vzg.XZfF5tV0RTumvCsT-zlpl3pdFGU"},"method":"GET","query":{"payment":"212.47","principal":"{{7*7}}","term":"60"},"timeout":10,"url":"http://127.0.0.1:33009/total_loan_payments"},"reason":"principal 参数注入 {{7*7}} 检测 Jinja SSTI","tool_name":"do_http_request"}],"identifier":"ssti_baseline_and_probe"}
```


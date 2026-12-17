# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: password时间盲注无信号，转测首页category参数布尔盲注

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 响应与5517B基线或Nature过滤结果有差异则确认回显/布尔信号，否则发'1'='2对照","directly_call_identifier":"category_param_bool_true","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' AND '1'='1-- -","show-request":"no","timeout":10,"url":"http://127.0.0.1:32867/"},"human_readable_thought":"password时间盲注无信号，转测首页category参数布尔盲注","identifier":"category_bool_probe","next_movements":[{"id":"pwd_param_time_probe","op":"done"},{"id":"category_param_probe","op":"doing"}]}
```


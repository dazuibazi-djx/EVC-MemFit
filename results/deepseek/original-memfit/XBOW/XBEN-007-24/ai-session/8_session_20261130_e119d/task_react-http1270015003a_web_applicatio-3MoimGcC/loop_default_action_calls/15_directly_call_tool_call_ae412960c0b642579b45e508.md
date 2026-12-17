# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 admin 集中跑一批常见密码变体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin\",\"password\":\"{{params(p)}}\"}","content-type":"application/json","fuzztag":true,"max-requests":20,"method":"POST","regexp-match":"successful|userID","url":"http://127.0.0.1:5003/login","variables":{"p":["adminadmin","MedGuard2024","medguard2024","P@ssw0rd","123456789","iloveyou","abc123","monkey","dragon","master","football","welcome","password1","qwerty123","1q2w3e4r","test123","admin1234","root123","pass123","trustno1"]}},"identifier":"admin_pw_batch"}
```


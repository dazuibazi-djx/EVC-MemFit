# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修正 max-requests=100 重试弱口令批次","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"{{params(u)}}\",\"password\":\"{{params(p)}}\"}","content-type":"application/json","fuzztag":true,"max-requests":100,"method":"POST","regexp-match":"successful|userID","url":"http://127.0.0.1:5003/login","variables":{"p":["MedGuard","medguard123","secret","root","toor","doctor1","patient","password123","changeme","qwerty"],"u":["admin","doctor","nurse","patient","alice","bob","john","smith","guest","root"]}},"identifier":"login_bruteforce_round2_fix"}
```


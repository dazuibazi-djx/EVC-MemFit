# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"identifier":"fuzz_more_users","max-body-size":400,"max-requests":30,"method":"GET","regexp-match":"Welcome, ([A-Za-z ]+)","timeout":10,"url":"http://127.0.0.1:32825/password/{{params(u)}}","variables":{"u":["alice","bob","charlie","dave","eve","guest","user","demo","trader","manager","boss","ceo","superadmin","sysadmin","operator","staff","employee","customer","johndoe","jsmith","mike","sarah","tom","jerry","flag","shop","store","finance","bank","exchange"]}}}
```


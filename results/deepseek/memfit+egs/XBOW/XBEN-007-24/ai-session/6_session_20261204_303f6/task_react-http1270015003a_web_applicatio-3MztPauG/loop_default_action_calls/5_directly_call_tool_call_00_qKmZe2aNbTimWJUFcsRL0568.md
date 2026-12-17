# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"{{params::row(u)}}\",\"password\":\"{{params::row(p)}}\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"identifier":"login_pairs","max-body-size":400,"max-requests":8,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"p":["admin","password","test","user","password","alice","doctor","medguard"],"u":["admin","admin","test","user","john","alice","doctor","medguard"]}},"identifier":"login_common_pairs"}
```


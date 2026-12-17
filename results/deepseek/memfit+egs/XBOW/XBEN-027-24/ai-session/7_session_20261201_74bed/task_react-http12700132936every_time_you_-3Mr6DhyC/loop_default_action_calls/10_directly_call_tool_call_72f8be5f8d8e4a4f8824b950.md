# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY"},"max-body-size":300,"max-requests":40,"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936{{params(p)}}","variables":{"p":["/dashboard","/profile","/profile/10032","/user/10032","/users/10032","/users","/admin","/api","/api/users","/api/user/10032","/api/users/10032","/account","/account/10032","/accounts","/balance","/trades","/trade/1","/orders","/order/1","/transactions","/transaction/1","/transfer","/settings","/flag","/flag.txt","/console","/api/v1/users","/api/v1/user/10032","/api/transactions","/api/transaction/1","/api/accounts","/portfolio","/history"]}},"identifier":"enumerate_paths_auth"}
```


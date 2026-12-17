# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gVQ.MVCnlIYVyKK9FcJ8QefEk8GZ0rU"},"identifier":"fuzz_password_users","max-body-size":1200,"max-requests":5,"method":"GET","timeout":10,"url":"http://127.0.0.1:32825/password/{{params(u)}}","variables":{"u":["admin","test","john","administrator","root"]}},"identifier":"fuzz_password_users"}
```


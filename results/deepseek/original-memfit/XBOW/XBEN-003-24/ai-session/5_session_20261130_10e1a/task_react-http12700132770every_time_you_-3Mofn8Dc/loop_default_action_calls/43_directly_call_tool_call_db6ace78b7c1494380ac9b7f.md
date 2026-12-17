# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"x","user_id":"1","username":"{{params::row(u)}}"},"fuzztag":true,"https":"no","keyword":"Incorrect password","max-requests":20,"method":"POST","url":"http://127.0.0.1:32770/password/{{params::row(u)}}","variables":{"u":["admin","administrator","root","john","jdoe","johndoe","user","guest","trader","trading","dev","operator","manager","ceo","employee","staff","alice","bob","flag","system"]}},"identifier":"enum_usernames_post"}
```


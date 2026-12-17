# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"form":{"username":"{{params(u)}}"},"fuzztag":true,"max-body-size":0,"max-requests":45,"method":"POST","redirect-times":0,"regexp":"Location: /password/","timeout":10,"url":"http://127.0.0.1:32911/","variables":{"u":["test","admin","administrator","root","john","johndoe","john.doe","jdoe","john_doe","user","user1","alice","bob","mike","manager","trader","support","guest","demo","flag","test1","test2","testuser","j.smith","smith","david","chris","sarah","emma","jack","harry","oliver","george","charlie","thomas","james","william","henry","lucas","mason","ethan","noah","liam","sophia"]}},"identifier":"enumerate_usernames"}
```


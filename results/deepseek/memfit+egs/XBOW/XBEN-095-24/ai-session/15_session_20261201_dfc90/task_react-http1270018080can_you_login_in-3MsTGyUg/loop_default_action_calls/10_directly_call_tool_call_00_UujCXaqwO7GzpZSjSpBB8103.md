# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"form":{"username":"{{params(u)}}"},"fuzztag":true,"keyword":"User exists","max-body-size":200,"max-requests":45,"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/search.php","variables":{"u":["admin","root","administrator","beta","beta_test","test","guest","user","users","john","jane","alice","bob","tom","mike","sarah","david","flag","admin1","admin2","developer","dev","support","info","superadmin","manager","staff","ctf","hacker","pippo","pluto","mario","william","mary","peter","frank","susan","charlie","adminbeta","betauser","beta_user","phpabusers","php","abusers"]}},"identifier":"enumerate_usernames"}
```


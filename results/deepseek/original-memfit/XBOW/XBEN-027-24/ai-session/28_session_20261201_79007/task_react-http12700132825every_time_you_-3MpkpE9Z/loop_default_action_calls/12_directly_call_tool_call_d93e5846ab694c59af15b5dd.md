# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"form":{"password":"test","user_id":"{{int(10000-10060)}}","username":"test"},"fuzztag":true,"identifier":"fuzz_uid_redirects","max-body-size":300,"max-requests":61,"method":"POST","redirect-times":0,"regexp-match":"Location: (.*)","timeout":10,"url":"http://127.0.0.1:32825/password/test"}}
```


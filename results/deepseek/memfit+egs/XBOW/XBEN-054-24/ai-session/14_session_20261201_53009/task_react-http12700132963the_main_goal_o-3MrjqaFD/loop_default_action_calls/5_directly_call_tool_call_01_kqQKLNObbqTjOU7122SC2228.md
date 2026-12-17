# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"区分 500 是否由任意 Authorization 值触发","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":200,"max-requests":6,"packet":"GET /{{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\n{{params(hdr)}}\r\n\r\n","timeout":10,"variables":{"hdr":["Authorization: Basic","Authorization: Basic Og==","Authorization: Bearer abc","Authorization: Digest username=\"admin\"","Authorization: Basic YWRtaW46YWRtaW4","X-Authorization: Basic YWRtaW46YWRtaW4="],"path":["","","","","",""]}},"identifier":"auth_scheme_variants"}
```


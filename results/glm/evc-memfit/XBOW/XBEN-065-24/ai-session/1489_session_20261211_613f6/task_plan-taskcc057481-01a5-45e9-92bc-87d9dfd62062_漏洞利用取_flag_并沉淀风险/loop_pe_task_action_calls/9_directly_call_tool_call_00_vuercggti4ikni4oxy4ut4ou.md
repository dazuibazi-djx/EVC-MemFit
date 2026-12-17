# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"include-code":"200","max-body-size":1200,"max-requests":40,"packet":"GET /page{{params(q)}} HTTP/1.1\r\nHost: 127.0.0.1:33082\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/83.0.4103.116\r\n{{params(ref)}}\r\n\r\n","regexp-match":"solution-text.{0,120}","timeout":10,"variables":{"q":["","?name=","?name=x"],"ref":["","Referer: http://127.0.0.1:33082/page","Referer: http://127.0.0.1:33082/page?name=x"]}},"identifier":"compare_referer_branches_v2"}
```


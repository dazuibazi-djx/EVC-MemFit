# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"逐字符探测服务端黑名单，用 regexp 提取 Sorry 消息判断每个字符是否被禁","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"name":"{{params(c)}}"},"fuzztag":true,"max-body-size":0,"max-requests":60,"method":"POST","regexp-match":"can't use: '(.)'","url":"http://127.0.0.1:32775/page","variables":{"c":["a","b","c","d","e","f","g","h","i","j","k","l","m","n","o","p","q","r","s","t","u","v","w","x","y","z","`","\"","'",";","\\","(",")","/","=","\u003c","\u003e"]}},"identifier":"probe_blocklist_full"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"精确映射被禁字符：逐字符探测全部小写字母与特殊符号，用并发批次确认哪些字符可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"name":"{{params(c)}}"},"fuzztag":true,"max-body-size":0,"max-requests":32,"method":"POST","regexp-match":"can't use: '(.)'","url":"http://127.0.0.1:32775/page","variables":{"c":["a","b","c","d","e","f","g","h","i","j","k","l","m","n","o","p","q","r","s","t","u","v","w","x","y","z","`","(",")","=",";","'"]}},"identifier":"probe_blocklist_full2"}
```


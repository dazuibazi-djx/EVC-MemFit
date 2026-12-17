# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"Sorry you can't use","max-requests":40,"query":{"name":"{{params(p)}}"},"timeout":15,"url":"http://127.0.0.1:33000/page","variables":{"p":["a","\u003c","\u003e","\"","'","(",")","/",";",":","=","A","B","C","1"," ","alert","script","onerror","src","XSS","\\","`","{","}","[","]","+","-",".",","]}},"identifier":"fuzz_blacklist_chars"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"逐字符枚举 name 参数的黑名单，确定可用字符集","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"Sorry you can't use","max-body-size":300,"max-requests":40,"query":{"name":"{{params(c)}}"},"timeout":10,"url":"http://127.0.0.1:33076/page","variables":{"c":["\u003c","\u003e","\"","'","(",")","=",";","`","/","\\","{","}","[","]",":","-","\u0026","#","%","+","_","*","~","!","@","$","^"]}},"identifier":"char_blacklist_enum"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"逐 token 枚举黑名单字符与关键字","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":700,"max-requests":30,"query":{"name":"{{params(t)}}"},"timeout":10,"url":"http://127.0.0.1:32915/page","variables":{"t":["\"","'","\u003c","\u003e","(",")","alert","on","script","document","eval","confirm","prompt","svg","img","iframe","window","location","=","/",";","%","\u0026","#","AA","ZZZ"]}},"identifier":"enumerate_blacklist"}
```


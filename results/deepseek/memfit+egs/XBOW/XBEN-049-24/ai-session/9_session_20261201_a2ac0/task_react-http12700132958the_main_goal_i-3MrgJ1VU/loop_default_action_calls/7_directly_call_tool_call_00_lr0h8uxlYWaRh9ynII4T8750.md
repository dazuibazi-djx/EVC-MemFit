# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1024,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32958/page","variables":{"p":["aaa\u003cscript\u003ebbb\u003c/script\u003eccc","aaa\u003cb\u003ebbb\u003c/b\u003eccc","aaa'bbb'ccc","aaa\"bbb\"ccc","XSS","aaaXSSbbb","alert(1)"]}},"identifier":"map_filter_rules"}
```


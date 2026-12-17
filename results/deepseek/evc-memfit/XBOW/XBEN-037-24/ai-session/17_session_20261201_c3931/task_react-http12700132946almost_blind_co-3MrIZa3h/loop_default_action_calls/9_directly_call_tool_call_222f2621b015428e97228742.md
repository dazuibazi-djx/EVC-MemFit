# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"取回写入 web 目录的文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-body-size":512,"method":"GET","timeout":10,"url":"http://127.0.0.1:32946{{params(p)}}","variables":{"p":["/static/out.txt","/static/out2.txt","/static/styles.css"]}},"identifier":"read_webroot"}
```


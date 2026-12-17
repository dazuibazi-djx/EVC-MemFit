# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"port9090_index","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:9090/"},"reason":"获取 9090 SimpleHTTP 目录列表","tool_name":"do_http_request"},{"identifier":"port9090_flag","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:9090/flag"},"reason":"试探 9090 下 /flag 文件","tool_name":"do_http_request"},{"identifier":"port9090_flag_txt","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:9090/flag.txt"},"reason":"试探 9090 下 flag.txt","tool_name":"do_http_request"}],"identifier":"probe_9090"}
```


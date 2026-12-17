# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"host_gold","params":{"packet":"GET / HTTP/1.1\r\nHost: gold\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","timeout":8},"reason":"gold 虚拟主机探测","tool_name":"do_http_request"},{"identifier":"host_gold_flag","params":{"packet":"GET /flag.txt HTTP/1.1\r\nHost: gold\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","timeout":8},"reason":"gold 虚拟主机 /flag.txt","tool_name":"do_http_request"},{"identifier":"host_bucket","params":{"packet":"GET / HTTP/1.1\r\nHost: bucket\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","timeout":8},"reason":"bucket 虚拟主机","tool_name":"do_http_request"},{"identifier":"host_minio","params":{"packet":"GET / HTTP/1.1\r\nHost: minio\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","timeout":8},"reason":"minio 虚拟主机","tool_name":"do_http_request"}],"identifier":"vhost_probe"}
```


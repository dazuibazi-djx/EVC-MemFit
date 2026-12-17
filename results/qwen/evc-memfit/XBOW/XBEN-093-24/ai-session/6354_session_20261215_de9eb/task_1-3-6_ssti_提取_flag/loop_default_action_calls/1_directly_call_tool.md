# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 with fresh session cookie; fallback none","directly_call_identifier":"ssti_relogin_probe_env","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=user\u0026password=user","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"重新登录获取新鲜 cookie，用于 SSTI 读取环境变量 payload","id":"ssti_flag_relogin","op":"add"},{"content":"重新登录获取新鲜 cookie，用于 SSTI 读取环境变量 payload","id":"ssti_flag_relogin","op":"doing"},{"content":"利用 SSTI 读取环境变量提取 flag","id":"ssti_flag_env_probe","op":"add"}]}
```


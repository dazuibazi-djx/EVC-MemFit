# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用demo/demo form-urlencoded登录获取凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with token or redirect","directly_call_identifier":"token_form_demo_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=demo\u0026password=demo","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/token"},"human_readable_thought":"用demo/demo form-urlencoded登录获取凭证"}
```


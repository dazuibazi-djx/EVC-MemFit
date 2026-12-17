# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察篡改user cookie后服务端行为（是否接受/重置/报错），用于交叉印证框架指纹与user可控性","directly_call_identifier":"fingerprint_user_cookie_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)set-cookie|error|exception","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/list"}}
```


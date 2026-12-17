# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_identifier":"ssti_mro_probe_post_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username={{''.__class__.__mro__}}\u0026password=x\u0026role=employee","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"directly_expectations":"~3s, 最终SSTI验证payload测试"}
```


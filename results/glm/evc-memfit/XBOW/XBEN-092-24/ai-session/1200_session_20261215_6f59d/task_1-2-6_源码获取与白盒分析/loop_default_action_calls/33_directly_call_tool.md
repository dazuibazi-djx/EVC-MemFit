# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, trigger PHP __wakeup or deserialization error to leak source code or internal object structure","directly_call_identifier":"probe_sku_add_php_object_injection_wakeup","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku[__wakeup]=1\u0026name=test\u0026description=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```


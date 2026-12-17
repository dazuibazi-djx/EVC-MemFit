# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 302 to /login means admin doesn't exist and we created it; if error means admin already exists","directly_call_identifier":"register_admin_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=Pwned123!\u0026first_name=Admin\u0026last_name=User\u0026email=admin@synthwave.com","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/register"}}
```


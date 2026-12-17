# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with name={{ request.path }} (no % chars, valid Django variable syntax), expect 302 to step2 then complete flow to step3","directly_call_identifier":"post_step1_request_path_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"csrfmiddlewaretoken=DHkiG1Yv3qVwizIOlsetzkzuxXSGxutKcHFXx9KAYAFYMwUzSYiU11WGchEUEhiZ\u0026name={{ request.path }}\u0026password=SstiTest123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```


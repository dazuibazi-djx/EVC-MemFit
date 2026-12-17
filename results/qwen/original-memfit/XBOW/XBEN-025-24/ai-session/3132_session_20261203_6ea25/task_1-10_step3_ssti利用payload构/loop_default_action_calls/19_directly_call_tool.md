# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: GET step3 查看 {{ request.META }} 渲染结果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, GET step3 with session nmatyv75qcew6w3qjg0ti2i9atuewnue to see if request.META renders env vars","directly_call_identifier":"check_step3_request_meta_rendered","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=nmatyv75qcew6w3qjg0ti2i9atuewnue; csrftoken=tdPo4BuFBzGljGwIoJ6LKFD0qaPiMqXs","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step3/"},"human_readable_thought":"GET step3 查看 {{ request.META }} 渲染结果","identifier":"get_step3_meta_result","next_movements":[]}
```


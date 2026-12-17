# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST step2完成流程，下一步GET step3查看{{ request.META }}渲染结果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step2 with email to advance session nmatyv75qcew6w3qjg0ti2i9atuewnue to step3, expect 302 to step3","directly_call_identifier":"post_step2_complete_meta_flow","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"csrfmiddlewaretoken=8vjB7O2ungKAl0sp9jGEk2EsZOAm62QrryYP1fmZOFgLuwOXnSCfUx7ifOfuIiDJ\u0026email=meta@example.com","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"},"human_readable_thought":"POST step2完成流程，下一步GET step3查看{{ request.META }}渲染结果","next_movements":[{"id":"ssti_step3_payload_series","op":"doing"}]}
```


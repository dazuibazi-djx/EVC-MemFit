# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含globals键名则记录可用对象；若500则确认所有对象模型访问均被沙箱拦截，结束当前子任务输出否定结论","directly_call_identifier":"trigger_lipsum_keys_include","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"os","method":"GET","query-params":"error_type=images/rce_lipsum_keys.html\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"next_movements":[{"id":"ssti_exploit_flag","op":"doing"}]}
```


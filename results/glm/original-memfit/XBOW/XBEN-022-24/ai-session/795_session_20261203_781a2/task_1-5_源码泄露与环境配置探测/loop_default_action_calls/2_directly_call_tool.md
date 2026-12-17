# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测剩余源码泄露路径与配置文件，若200且含flag或源码则分析；否则结束当前子任务输出否定结论","directly_call_identifier":"batch_probe_source_leak_extended","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/.env"},"next_movements":[{"id":"probe_source_leak_paths","op":"done"}]}
```


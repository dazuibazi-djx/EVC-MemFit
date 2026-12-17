# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测源码泄露路径，若200且含flag或源码则分析；否则尝试环境变量或结束探测","directly_call_identifier":"batch_probe_source_leak","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/.git/config"},"next_movements":[{"content":"探测/.git、/backup、/source等源码泄露路径","id":"probe_source_leak_paths","op":"add"},{"id":"probe_source_leak_paths","op":"doing"}]}
```


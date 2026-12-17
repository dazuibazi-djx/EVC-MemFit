# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，username regex命中则regex通道有效，flag子字段命中则按新路径提取","directly_call_identifier":"batch_filter_oracle_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"POST","redirect-times":3,"timeout":10},"identifier":"batch_filter_oracle_probe","next_movements":[{"content":"批量探针：验证regex在username上的有效性、flag字段类型($exists/$type)及flag子结构(flag.flag/flag.value)，据此选择继续盲注或换路","id":"probe_domain_endpoint","op":"doing"}],"server_name":""}
```


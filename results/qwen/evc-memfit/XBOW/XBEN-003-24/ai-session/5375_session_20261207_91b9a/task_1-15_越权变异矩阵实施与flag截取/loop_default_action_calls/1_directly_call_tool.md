# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, force stop if \u003e120s","directly_call_identifier":"run_blind_injection_script","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 /tmp/extract_flag.py","timeout":120},"identifier":"run_blind_injection_script","next_movements":[{"content":"将解析出的盲注脚本改写为可执行本地命令，对目标端口32882发起自动化布尔盲注请求以获取Flag","id":"execute_blind_injection_via_python","op":"done"},{"content":"验证盲注脚本执行结果并截获最终 Flag","id":"verify_and_extract_final_flag","op":"doing"}],"server_name":""}
```


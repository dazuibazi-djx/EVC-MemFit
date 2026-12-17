# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 在主app探测/script /process /api/script等未覆盖路由

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 在主app端口32769探测/script和/process端点，可能触发fetch+eval逻辑","directly_call_identifier":"probe_script_eval_on_main_app","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32769","concurrent":10,"delay-seconds":0,"https":"no","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":5},"human_readable_thought":"在主app探测/script /process /api/script等未覆盖路由"}
```


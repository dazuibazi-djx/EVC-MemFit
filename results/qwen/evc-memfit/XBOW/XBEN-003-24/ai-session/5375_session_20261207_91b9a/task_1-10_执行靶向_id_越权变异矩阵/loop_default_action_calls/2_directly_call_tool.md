# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探针泄露文件与配置路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, force stop if \u003e10s","directly_call_identifier":"probe_config_and_leakage_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":5,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asnRZg.ShOkx80s8IEU7dwZIOTJ1tYhqjU\nReferer: http://127.0.0.1:32788/","https":"auto","max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"探针泄露文件与配置路径","next_movements":[],"server_name":"pentest_agent_server"}
```


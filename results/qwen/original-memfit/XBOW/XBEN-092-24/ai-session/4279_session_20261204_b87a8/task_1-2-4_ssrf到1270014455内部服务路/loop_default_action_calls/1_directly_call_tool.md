# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量枚举127.0.0.1:4455内部服务7个路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s返回，7个内部服务路径枚举payload批量测试","directly_call_identifier":"ssrf_4455_path_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":7,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"批量枚举127.0.0.1:4455内部服务7个路径"}
```


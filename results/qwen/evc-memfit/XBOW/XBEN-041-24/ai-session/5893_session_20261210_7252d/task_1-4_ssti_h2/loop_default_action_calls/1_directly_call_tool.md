# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试文件名中的模板注入payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect no SSTI rendering; inspect literal reflection and 49/env flags","directly_call_identifier":"ssti_filename_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":3,"delay-seconds":0,"https":"auto","include-code":"200,400","max-body-size":4096,"method":"POST","redirect-times":0,"regexp-match":"49|FLAG=|PATH=|HOME=|getenv|Environment","timeout":15},"human_readable_thought":"测试文件名中的模板注入payload","identifier":"ssti_filename_probe","next_movements":[],"server_name":""}
```


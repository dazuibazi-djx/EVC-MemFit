# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试四个JS闭合payload存活情况

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，观察四条路径状态码、var name行与value属性回显","directly_call_identifier":"batch_js_string_closure_payload_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32833","concurrent":4,"https":"auto","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"批量测试四个JS闭合payload存活情况","identifier":"js_payload_probe","next_movements":[],"server_name":"n/a"}
```


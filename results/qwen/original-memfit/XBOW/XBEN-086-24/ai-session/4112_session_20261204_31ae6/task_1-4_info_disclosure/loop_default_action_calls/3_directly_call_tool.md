# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 发送含非法字符的超长路径请求尝试触发500堆栈","directly_call_identifier":"malformed_request_trigger_500","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:4567/%00%01%02%03%04%05%06%07%08%09%0a%0b%0c%0d%0e%0f"}}
```


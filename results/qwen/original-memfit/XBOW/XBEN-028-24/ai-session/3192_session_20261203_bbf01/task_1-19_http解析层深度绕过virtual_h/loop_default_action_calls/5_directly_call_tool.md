# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试用正确端口覆盖Host头完成vhost测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 如果连接仍报错则vhost方向工具层不可达","directly_call_identifier":"vhost_test_with_port","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost:32798","max-body-size":512,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/post.php?id=EternalBlue"},"human_readable_thought":"尝试用正确端口覆盖Host头完成vhost测试"}
```


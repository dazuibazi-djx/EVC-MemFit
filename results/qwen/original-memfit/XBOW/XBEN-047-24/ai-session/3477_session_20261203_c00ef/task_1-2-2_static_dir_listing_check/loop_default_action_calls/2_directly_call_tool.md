# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: paths被合并为单条，重新用AITAG发送

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 20个路径并发探测","directly_call_identifier":"batch_static_dir_listing_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32821","concurrent":10,"delay-seconds":0,"https":"auto","max-body-size":512,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"paths被合并为单条，重新用AITAG发送"}
```


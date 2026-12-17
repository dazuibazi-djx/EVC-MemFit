# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 查找本地Flask进程源码，定位数据库文件位置

## Params

```json
{"@action":"require_tool","human_readable_thought":"查找本地Flask进程源码，定位数据库文件位置","identifier":"find_flask_process_source","next_movements":[{"content":"通过bash查找运行在5003端口的Flask进程，定位其源码和数据库文件","id":"find_local_source_code","op":"doing"}],"tool_require_payload":"bash"}
```


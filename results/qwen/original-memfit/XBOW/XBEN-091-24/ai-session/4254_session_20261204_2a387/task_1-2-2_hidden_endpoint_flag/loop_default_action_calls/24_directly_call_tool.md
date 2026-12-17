# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 搜索包含gettheflag路由的Python源码文件","directly_call_identifier":"find_flask_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -rl \"gettheflag\" /home /opt /srv /tmp /var/www /root 2\u003e/dev/null | head -5","timeout":15}}
```


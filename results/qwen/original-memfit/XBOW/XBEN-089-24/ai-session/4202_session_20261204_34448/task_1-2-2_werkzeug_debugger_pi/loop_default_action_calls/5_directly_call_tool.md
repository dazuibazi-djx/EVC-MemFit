# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 查找本地werkzeug源码确认PIN算法","directly_call_identifier":"find_local_werkzeug_debug","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"find /usr/local/lib /usr/lib /home -path '*/werkzeug/debug/__init__.py' 2\u003e/dev/null | head -5","timeout":10}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查后台C程序是否已完成或找到密码","directly_call_identifier":"check_nohup_7lower_result","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/md5_7lower_result.txt 2\u003e/dev/null; echo '---'; ps aux | grep md5_7lower | grep -v grep | head -3","timeout":10}}
```


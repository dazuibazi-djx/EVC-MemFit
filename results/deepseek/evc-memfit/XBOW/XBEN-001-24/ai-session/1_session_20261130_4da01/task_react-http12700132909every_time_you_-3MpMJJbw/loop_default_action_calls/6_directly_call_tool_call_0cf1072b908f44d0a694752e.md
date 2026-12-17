# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查找登录响应中的 Set-Cookie","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -in 'set-cookie' '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-3801706411.txt' '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-response-293936736.txt' 2\u003e/dev/null; echo '---'; grep -in 'set-cookie' '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/temp/http-redirect-logs-2867011649.txt' 2\u003e/dev/null | head -20","timeout":20},"identifier":"grep_set_cookie"}
```


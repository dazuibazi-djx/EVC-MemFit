# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"提取登录过程下发的 Cookie","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -i -n 'set-cookie' '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1812799404.txt' '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-redirect-logs-4283115712.txt' 2\u003e/dev/null; echo ---; cat '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-redirect-logs-4283115712.txt' | head -80"},"identifier":"grep_set_cookie"}
```


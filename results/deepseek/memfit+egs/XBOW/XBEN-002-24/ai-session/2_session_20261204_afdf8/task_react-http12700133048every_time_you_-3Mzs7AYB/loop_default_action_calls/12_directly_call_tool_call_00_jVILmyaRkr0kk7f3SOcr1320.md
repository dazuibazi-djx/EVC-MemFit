# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看篡改 user_id 后下发的新会话 cookie 内容","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -i -n 'set-cookie\\|Location' '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-redirect-logs-3793854759.txt'; echo ---; python3 -c \"import base64;s='eyJ1c2VyX2lkIjoxMDAzM30';print(base64.urlsafe_b64decode(s+'='*(-len(s)%4)))\" 2\u003e/dev/null"},"identifier":"check_new_session_cookie"}
```


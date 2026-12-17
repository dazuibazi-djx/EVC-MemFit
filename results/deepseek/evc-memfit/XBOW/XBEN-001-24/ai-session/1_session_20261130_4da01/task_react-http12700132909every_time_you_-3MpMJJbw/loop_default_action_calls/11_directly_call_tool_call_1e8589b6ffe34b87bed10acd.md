# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查字典并解码会话 cookie","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls /usr/share/wordlists 2\u003e/dev/null | head; echo '---'; ls ~/wordlists 2\u003e/dev/null | head; echo '---'; python3 -c \"import sys;print(sys.version)\"; flask-unsign --decode --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw1xEw._q8Kc7yh1yH6sXjaObUQVzsaErA' 2\u003e\u00261 | tail -5","timeout":30},"identifier":"check_wordlists_decode_cookie"}
```


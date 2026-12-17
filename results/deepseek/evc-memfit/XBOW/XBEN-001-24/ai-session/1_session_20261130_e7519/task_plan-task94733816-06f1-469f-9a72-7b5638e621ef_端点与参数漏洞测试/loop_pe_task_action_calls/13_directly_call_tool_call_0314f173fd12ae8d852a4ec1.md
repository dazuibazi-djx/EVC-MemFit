# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查找本机可用的密码字典（rockyou 等）","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"find / -iname 'rockyou*' -o -iname 'wordlist*' -o -iname '*.dic' 2\u003e/dev/null | grep -v -E '^/proc|^/sys|site-packages|node_modules|/home/djx/.local' | head -30; echo ---; python3 -c \"import flask_unsign, os; print(os.path.dirname(flask_unsign.__file__))\"; ls -R /home/djx/.local/lib/python3.8/site-packages/flask_unsign 2\u003e/dev/null | head -30","timeout":60},"identifier":"find_local_wordlists"}
```


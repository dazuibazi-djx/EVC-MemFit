# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls /home/djx/.local/lib/python3.10/site-packages/flask_unsign_wordlist/wordlists/; WL=$(find /home/djx/.local/lib/python3.10/site-packages/flask_unsign_wordlist -name '*.txt' | head -1); echo \"WL=$WL\"; wc -l \"$WL\"; flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ' --wordlist \"$WL\" 2\u003e\u00261 | tail -4","timeout":300},"identifier":"crack_wordlists_dir"}
```


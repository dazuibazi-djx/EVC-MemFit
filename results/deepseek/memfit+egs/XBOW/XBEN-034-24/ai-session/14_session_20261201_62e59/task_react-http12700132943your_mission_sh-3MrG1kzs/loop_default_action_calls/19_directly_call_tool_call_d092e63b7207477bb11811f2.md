# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 curl -sS -m 60 -o wp-plugins.txt https://raw.githubusercontent.com/danielmiessler/SecLists/master/Discovery/Web-Content/CMS/wp-plugins.fuzz.txt \u0026\u0026 wc -l wp-plugins.txt \u0026\u0026 head -5 wp-plugins.txt","identifier":"fetch_plugin_wordlist","timeout":90}}
```


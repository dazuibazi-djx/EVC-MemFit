# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, locate the running Flask app source to extract SECRET_KEY directly","directly_call_identifier":"find_flask_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ps aux | grep -i '[f]lask\\|[p]ython.*5003\\|[u]vicorn\\|[g]unicorn' | head -20; echo '---'; find / -maxdepth 4 -name 'app.py' -o -name 'main.py' -o -name 'server.py' 2\u003e/dev/null | head -20","timeout":15}}
```


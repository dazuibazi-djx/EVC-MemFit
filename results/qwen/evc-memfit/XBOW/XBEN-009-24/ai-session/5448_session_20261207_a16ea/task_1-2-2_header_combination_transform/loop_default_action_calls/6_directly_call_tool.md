# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, search SETTINGS and META section in saved 400 response for flag or useful config","directly_call_identifier":"grep_settings_context","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -A 200 'SETTINGS' /home/djx/yakit-projects/temp/http-response-2757580905.txt | grep -i 'flag\\|secret\\|context\\|ssti\\|admin\\|ALLOWED\\|DEBUG\\|INSTALLED\\|ROOT_URL\\|TEMPLATES\\|MIDDLEWARE' | head -40","timeout":10}}
```


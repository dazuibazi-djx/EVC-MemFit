# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-056-24-ssti_secret_art_gallery-1\ntimeout 20 docker exec $C sh -c 'echo \"===== views.py =====\"; cat /app/accounts/views.py; echo \"===== forms.py =====\"; cat /app/accounts/forms.py; echo \"===== models.py =====\"; cat /app/accounts/models.py' 2\u003e\u00261","timeout":40},"identifier":"read_views_forms_models"}
```

